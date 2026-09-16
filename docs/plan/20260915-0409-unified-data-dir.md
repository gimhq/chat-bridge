# 20260915-0409-unified-data-dir One root directory for config, data, logs and temp files

- **status**: completed
- **createdAt**: 2026-09-15 04:09
- **approvedAt**: 2026-09-15 04:20
- **relatedTask**: 20260915-0409-unified-data-dir

## Context

bkd (`/srv/bkd`): one install root (`ROOT_DIR`, else `LODE_DIR`); `data/db/`, `data/logs/bkd.log`,
`data/uploads/` inside it; lode's own `versions/`, `state.json`, `runtime/` sit next to `data/`.
lode's integration guide recommends `DATA_DIR > LODE_DIR > ROOT_DIR` so the same binary works
with and without lode.

chat-bridge today:

| What | Where |
|---|---|
| config file | `-config`, `CHATBRIDGE_CONFIG`, else `./chat-bridge.yaml` (cwd) |
| bridge database | `<data_dir>/chatbridge.db` (`storage.data_dir`, default `./data`, cwd-relative) |
| media | `<data_dir>/media/<aa>/<sha256>`, `<data_dir>/media/tmp/` |
| adapter sessions | `<data_dir>/accounts/<id>/` (`whatsmeow.db`, Telegram `session.json` `updates.json` `peers.json`, Matrix `session.json` `crypto.db`, connector `bridgev2.db`) |
| logs | stdout JSON only; connector zerolog on stderr |
| temp files | connector media in the system temp dir (`os.CreateTemp("")`) |
| container | `CHATBRIDGE_STORAGE_DATA_DIR=/data`, volume `/data` |

No data compatibility is needed (development, schema just reset).

## Proposal

1. **Root.** New setting `root_dir` (`CHATBRIDGE_ROOT_DIR`); when unset: `LODE_DIR` if lode runs
   chat-bridge, else the working directory. Everything below is relative to it unless configured
   absolutely.
2. **Layout** (bkd-style):
   ```
   <root>/
     chat-bridge.yaml          # default config file (was ./chat-bridge.yaml)
     data/                     # storage.data_dir default (was ./data)
       db/chatbridge.db
       media/<aa>/<sha256>
       accounts/<id>/          # adapter sessions, unchanged inside
       logs/chat-bridge.log    # + rotated chat-bridge-<time>.log.gz
       tmp/                    # media writes in flight and connector temp files
   ```
   `media/tmp` moves to `data/tmp`; the connector's temp files move there too.
3. **Logs.** `log.file` (`CHATBRIDGE_LOG_FILE`, default `<data_dir>/logs/chat-bridge.log`, `off`
   disables) receives the same JSON lines as stdout; rotation by size with `log.max_size_mb`
   (default 20) and `log.max_files` (default 5), compressed. Uses
   `gopkg.in/natefinch/lumberjack.v2` v2.2.1 (latest; already in `go.sum` through mautrix's
   zeroconfig). The connector's zerolog writes into the same logger instead of stderr.
4. **Deployments.** lode config needs no env at all (root = `LODE_DIR`); the `[env]` block goes.
   Container: `CHATBRIDGE_ROOT_DIR=/srv/chat-bridge`, volume on it, config at
   `/srv/chat-bridge/chat-bridge.yaml`; compose mounts `./chat-bridge:/srv/chat-bridge`.
   Container file logging stays on (the volume keeps it) and stdout keeps working for
   `docker logs`.
5. **Docs and tests.** `api.md` §2.2 (root_dir, log.*), `storage.md` §1, README, `.env.example`,
   `chat-bridge.example.yaml`, lode config, Dockerfile, compose; config tests (root resolution with
   and without `LODE_DIR`, derived paths), media/tmp test, a logger test that writes and rotates.

## Risks

- Existing development data directories do not match the new layout (no migration by decision).
- File logging duplicates stdout in containers; set `log.file: off` where only `docker logs` is
  wanted.
- `LODE_DIR` fallback means a stray `LODE_DIR` in the environment moves the root.

## Scope

- `internal/config`, `cmd/chat-bridge/main.go`, `internal/media`, `internal/adapters/connector`
  (temp dir, logger), `go.mod`
- `Dockerfile`, `compose.yaml`, `.env.example`, `chat-bridge.example.yaml`,
  `docs/chat-bridge.lode.toml`, `docs/{api,storage}.md`, README

## Alternatives

- Keep today's layout and only add `log.file`: smallest change, but config and data stay
  cwd-relative and lode still needs two env vars.
- Logs to stdout only and let lode / Docker / systemd capture them: no rotation code, but lode
  does not persist child output to a file, so a lode install would have no log history.

## Annotations

- 2026-09-15 04:35 — implemented as proposed. Notes:
  - The root is not a config key (`ROOT_DIR` would map to `root.dir`): `-root`, then
    `CHATBRIDGE_ROOT_DIR` (skipped by the env provider like `CHATBRIDGE_CONFIG`), then `LODE_DIR`,
    then the working directory. `Config.RootDir`, `DBPath()`, `MediaDir()`, `TempDir()`.
  - Temp files: `main` points `TMPDIR` / `TMP` / `TEMP` at `data/tmp`, so the connector and any
    library temp file land there without plumbing; `media.Open(root, tmp)`.
  - Logging lives in `internal/logging`: stdout plus a lumberjack file; the file is written before
    stdout so a broken stdout pipe never costs the file its lines (found while testing under lode);
    `ZerologWriter` feeds the bridgev2 connector's zerolog into the same logger.
  - `log.max_files` must be at least 1 (lumberjack treats 0 as "keep all").
  - The lode config lost its `[env]` block: lode's directory is the root.
  - Verified: Go gate (gofmt, vet, all tests, build) and the `tgbridge` vet / tests / build; a
    direct run with `-root` creates `chat-bridge.yaml` lookup and `data/{db,media,tmp,logs}` with
    the log file matching stdout; under lode (seeded archive, config without `[env]`) the root is
    the lode directory, and SIGTERM to lode stops chat-bridge, whose "shutting down" line reaches
    the log file.
