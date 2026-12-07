# Architecture

chat-bridge is one Go process that logs in to chat accounts on several platforms and exposes them
through one HTTP API. It serves a single owner; state is SQLite plus files on disk.

```
 platforms            adapters                       core                 HTTP :8080            consumers

 WhatsApp  <-> whatsapp (whatsmeow) ------\
 Telegram  <-> telegram (gotd) ------------\
 Matrix    <-> matrix (mautrix-go) ---------\    +--------------+     /v1  REST, long-poll,
 Signal    <-> signal ----\                  +-->|     core     |<--> SSE ----------------<-- apps, bots
 Telegram  <-> tgbridge --+-> connector ----/    +--------------+     /ui/ management UI -<-- browser
               (hosted mautrix bridgev2)   /        |    |    |
 any       <-> remote adapter process ----/         |    |    +--- webhooks (outgoing) ---> apps
               (WebSocket + JSON-RPC,               |    |
                /adapter/v1)                        |    +--- lode state.json (when supervised)
                                                    v
                                     SQLite + media blobs + accounts/<id>/
```

## Principles

- The core is the only owner of consumer-visible state. Adapters are interchangeable executors: they
  report through a `Sink` and never touch the bridge database.
- An adapter is identified by `platform/instance`. Several instances may serve one platform; every
  account is bound to one (`accounts.adapter`). An adapter leaving or returning changes account
  status, never account data.
- Features are capabilities. An adapter declares what it can do, optionally per account; the core
  answers `422 unsupported` for the rest.
- The event log is the integration point. A change and its event are written in one transaction,
  and long-poll, SSE and webhooks all read the same log by cursor.

## Components

| Package | Role |
|---|---|
| `cmd/chat-bridge` | Entrypoint: config, logging, store, adapters, HTTP server. `adapters_<tag>.go` add the build-tagged adapters |
| `internal/config` | Defaults < YAML file < `CHATBRIDGE_*` env; resolves the root and data directories |
| `internal/logging` | JSON log lines on stdout and in a size-rotated file |
| `internal/server` | Chi router, bearer auth, handlers, the embedded UI |
| `internal/core` | All behavior: accounts and login, chats, messages, media policy, persons, requests, tokens, events, webhooks, supervisor |
| `internal/store` | SQLite persistence and embedded migrations |
| `internal/media` | Blob storage addressed by SHA-256 |
| `internal/model` | Types shared by the API, core and adapters |
| `internal/lode` | Vendored SDK for the lode supervisor |
| `internal/webui` | `go:embed` of the built UI |
| `internal/adapter` | The contract: `Adapter`, optional capability interfaces, `Sink`; `fake` for tests |
| `internal/adapters/*` | Implementations, see below |
| `web/` | Management UI: React, Vite, TanStack Router and Query, shadcn/ui on Base UI; a plain consumer of `/v1` |

Dependencies point one way:

```
cmd -> server -> core -> store -> model
                   |---> media, lode
                   \---> adapter (the contract only) -> model
       adapters/* -----> adapter
```

`core` imports no platform implementation. `adapters/remote` is the one adapter package that imports
`core`, because remote adapters attach and detach while the process runs.

## Adapters

| Adapter (`platform/instance`) | Library | Build tag | State in `accounts/<id>/` |
|---|---|---|---|
| `whatsapp/local` | whatsmeow | none | `whatsmeow.db` |
| `telegram/local` | gotd; user and bot accounts | none | `session.json`, `updates.json`, `peers.json` |
| `matrix/local` | mautrix-go | `goolm` (mandatory: pure-Go E2EE) | `session.json`, `crypto.db` |
| Signal | mautrix-signal in `connector` | `signal` (cgo, libsignal) | `bridgev2.db` |
| `telegram/bridgev2` | mautrix-telegram in `connector` | `tgbridge` (cgo); also needs `adapters.telegram.bridgev2` | `bridgev2.db` |
| remote | any language | none; needs `server.adapter_token` | owned by the remote process |

- `connector` hosts mautrix bridgev2 network connectors by implementing their Matrix side as a
  virtual homeserver that feeds the sink ([adapter-protocol.md](adapter-protocol.md) §11).
- `base` holds what in-process adapters share; `matrixcontent` converts Matrix content to
  `model.Content` for both `matrix` and `connector`.

## Data flow

- **Inbound**: adapter → `Sink.Events` → one SQLite transaction per batch (rows + event log) → the
  in-process bus wakes long-poll, SSE and the webhook worker. Attachments are rows first; bytes
  arrive later through `Sink.PutMedia`, per `media.auto_download`.
- **Outbound**: HTTP → core checks token scope, account status and capability, resolves uploads →
  adapter sends → core stores the message and emits `message.new`. A repeated `client_id` returns
  the stored row.
- **Login**: a platform-agnostic step machine (`input` / `display` / `done` / `failed`) driven by the
  adapter, reported as `account.login_step` events.
- **Requests**: invites, join requests and calls become `requests` rows keyed by the adapter's stable
  key; answers go back through `RequestAnswerer`.
- **Button presses**: held in memory and emitted as `message.button`; the first answer wins, and the
  core answers with no text after `events.press_timeout_s`.
- **Identity**: contacts on different accounts join into a Person, by hand or by shared phone. When a
  platform re-addresses a user (WhatsApp phone number → LID), the core moves the stored rows.

Background workers in the core: webhook delivery (HMAC-signed, retried with backoff); GC every 10
minutes (expired uploads, event retention, expired requests); the lode state watcher.

## Access control

| Surface | Credential |
|---|---|
| `/v1` | `server.token` (admin, unrestricted) or a scoped token |
| `/adapter/v1` | `server.adapter_token`; not mounted without one |
| `/ui/`, `/healthz`, `/readyz` | none; the UI asks for the admin token and calls `/v1` |

The server puts a scoped token's id in the request context; the core resolves it on every request to
an allowlist of contacts and chats and filters by it. A context without a token id (admin,
adapters, workers) is unrestricted. Routes are `adminOnly` unless opened deliberately;
`TestScopedTokenRouteAllowlist` walks the router to enforce it.

## Storage

```
<root>/                     -root, CHATBRIDGE_ROOT_DIR, LODE_DIR, else the working directory
  chat-bridge.yaml          optional config
  data/                     storage.data_dir
    db/chatbridge.db        everything the API serves
    media/<aa>/<sha256>     attachment bytes
    accounts/<id>/          adapter-private session state
    logs/  tmp/             no state
```

## Build and deployment

| Artifact | Tags | Adapters |
|---|---|---|
| Container image (`Dockerfile`) | `goolm,signal,tgbridge`, cgo | all |
| Release archives (linux, macOS, Windows; x64, arm64) | `goolm`, no cgo | all except Signal and `telegram/bridgev2` |

- `ci.yml` gates `main` and pull requests; `release.yml` publishes archives for a `v*` tag; `deps.yml`
  updates Go dependencies weekly and, when CI passes, pushes to `main` and releases the next patch
  version with everything then on `main`.
- Under [lode](https://github.com/dotns/lode) a release archive upgrades in place: the bridge reads
  and requests changes through `state.json`, exposed as `/v1/supervisor` ([api.md](api.md) §4.14),
  and lode rolls back a version that never becomes ready.

## Details

- HTTP API: [api.md](api.md)
- Adapter contract: [adapter-protocol.md](adapter-protocol.md)
- Storage layout, schema, retention: [storage.md](storage.md)
- Platform decision and roadmap: [whatsapp-feasibility.md](whatsapp-feasibility.md)
