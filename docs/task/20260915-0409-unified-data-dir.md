# 20260915-0409-unified-data-dir One root directory for config, data, logs and temp files

- **status**: completed
- **priority**: P2
- **owner**: worker-a/session-chatbridge-01
- **createdAt**: 2026-09-15 04:09

## Description

The user asked whether chat-bridge has one data directory that also holds logs, modelled on
`/srv/bkd/data` (`db/`, `logs/bkd.log`, `uploads/` under a root pinned by `ROOT_DIR`, falling back
to `LODE_DIR`).

Today chat-bridge spreads its files: the config file is looked up in the working directory,
`storage.data_dir` (default `./data`) holds `chatbridge.db`, `media/` and `accounts/<id>/`, logs
go only to stdout (the bridgev2 connector's zerolog to stderr), and the connector writes temp
files to the system temp directory. Under lode the working directory is the per-version
directory, so two absolute env vars are needed to keep anything.

Acceptance: see `docs/plan/20260915-0409-unified-data-dir.md` (approved and implemented).

## ActiveForm

Unifying the data directory

## Dependencies

- **blocked by**: (none)
- **blocks**: (none)

## Notes

Plan: `docs/plan/20260915-0409-unified-data-dir.md`.
- complete: one root (`-root` / CHATBRIDGE_ROOT_DIR / LODE_DIR / cwd) with chat-bridge.yaml and data/{db,media,accounts,logs,tmp}; rotated log file; Go gates, a direct run and a lode run verified
