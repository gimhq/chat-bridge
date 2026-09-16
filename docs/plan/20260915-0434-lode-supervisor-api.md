# 20260915-0434-lode-supervisor-api Upgrade, roll back and restart through lode from the API

- **status**: completed
- **createdAt**: 2026-09-15 04:34
- **approvedAt**: 2026-09-16 00:00
- **relatedTask**: 20260915-0434-lode-supervisor-api

## Context

- lode SDK (`dotns/lode` `sdks/`, v0.3.2): `Read()` state; `RequestUpdate(version | "latest")`,
  `Rollback(version | "")` (to `last_good`), `Reboot()` (bump `restart_nonce`), `Hold()` /
  `Release()`, `MarkReady()`, `Watch()` with change callbacks; helpers `IsSupervised()`
  (`LODE_DIR` set), `ActiveVersion()`. lode polls `state.json` about once a second and does
  download → verify → install → observe → commit or roll back itself; it reports lifecycle
  status, not progress.
- Go SDK: one stdlib file, `syscall.Flock` (does not build on Windows, which our release
  targets); the `sdks` sub-module has no tagged versions, so it cannot be `go get` at a release.
- bkd: copies the SDK, `GET` upgrade status, `POST` upgrade (latest), rollback, restart; calls
  `MarkReady` once serving so lode runs with `readiness = "state"`.
- chat-bridge: `/v1/status` and `/v1/platforms` are the only meta routes; the System page shows
  status, platforms and webhooks. The lode config uses `readiness = "none"`.

## Proposal

1. **SDK.** Copy `sdks/lode.go` from lode v0.3.2 into `internal/lode` unchanged except the package
   header (source, version and MIT notice), behind `//go:build unix`; a non-Unix file reports "not
   supervised" so Windows builds keep working.
2. **Core.** `Supervisor` view over the SDK: `Status()`, `Upgrade(version)`, `Rollback(version)`,
   `Restart()`. Outside lode every call reports `supervised: false` and the mutations fail as
   unsupported. A watcher (SDK `Watch`, 1 s) emits `supervisor.updated` when lode's state changes,
   so the UI follows an upgrade live.
3. **API** (`api.md` §4.14):

   | Method | Path | Body | Result |
   |---|---|---|---|
   | GET | `/v1/supervisor` | | `{supervised, version, status, current, last_good, available, has_update, target, channel, hold, last_check, last_error, history[]}` |
   | POST | `/v1/supervisor/upgrade` | `{version?}` (default `latest`) | 202 status |
   | POST | `/v1/supervisor/rollback` | `{version?}` (default `last_good`) | 202 status; 409 when there is nothing to roll back to |
   | POST | `/v1/supervisor/restart` | | 202 status |

   Not under lode: `GET` answers `supervised: false`, the `POST`s `422 unsupported`. An upgrade or
   restart stops this process shortly after the 202, so clients reconnect.
4. **Readiness.** Once the HTTP listener is up, call `MarkReady()` when supervised; the lode config
   switches to `readiness = "state"` (`ready_timeout = 30`), so lode commits a version only after
   it actually serves and rolls back one that never does.
5. **UI.** System page card "版本与升级": running version, lode status, available version, last
   check and error, history; buttons 升级到最新, 回滚到 last_good, 重启 with confirmation; hidden
   actions and a note when not supervised; live through `supervisor.updated`.
6. **Tests.** SDK wrapper against a temp `LODE_DIR` with a hand-written `state.json` (status,
   upgrade writes `target`, rollback to `last_good` or error, restart bumps the nonce, unsupervised
   errors); server routes; watcher event; Vitest for the card; a lode run: `POST
   /v1/supervisor/restart` makes lode restart chat-bridge, readiness commits the version.

## Risks

- `state.json` is shared with lode; the SDK's flock + atomic rename is the only safety — keep the
  copy byte-identical to upstream so updates are a file replace.
- Upgrade and restart are not authenticated beyond `server.token`; anyone with the token can
  restart the bridge.
- No download progress (lode does not report it).
- A copied SDK does not follow upstream fixes automatically; `internal/lode` records the version.

## Scope

- `internal/lode` (new), `internal/core` (supervisor, watcher), `internal/server`, `cmd/chat-bridge`
  (ready), `docs/chat-bridge.lode.toml`, `docs/api.md`, `web/src/features/system`,
  `web/src/shared/api`, tests

## Alternatives

- `go get github.com/dotns/lode/sdks@<commit>` as a pseudo-version: no copy, but untagged,
  and it still breaks the Windows build.
- Shell out to `lode-cli update|rollback|restart`: needs the binary on PATH inside the version
  directory and parses text output.
- Expose `hold` / `release` too: useful for maintenance, not asked for; easy to add later.

## Annotations

- 2026-09-16 05:50 — implemented as proposed. Notes:
  - `internal/lode/lode.go` is the upstream v0.3.2 file with only a header added (`//go:build unix`);
    `lode_other.go` mirrors the used surface for Windows, which the release workflow builds.
  - The watcher polls every 2 s and emits only on a change, but a request (upgrade, rollback,
    restart) always emits: lode stops the process a second later, and a restart changes no reported
    field at all, so the client would otherwise see nothing.
  - `Core.Version` carries the binary version into the status (the HTTP layer already had it).
  - `MarkReady` runs right after the listener is up, and the lode config switched to
    `readiness = "state"` with `ready_timeout = 30`.
  - Verified: Go gate and the tgbridge gate, a Windows cross-build (the stub), web lint / typecheck /
    43 tests / build; under a real lode: status reports supervised with the running version, readiness
    is recorded, `POST /v1/supervisor/restart` answers 202 and lode relaunches the child (new pid,
    service back, `supervisor.updated` in the event log), the UI still serves.
