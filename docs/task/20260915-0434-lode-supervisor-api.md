# 20260915-0434-lode-supervisor-api Upgrade, roll back and restart through lode from the API

- **status**: completed
- **priority**: P2
- **owner**: worker-a/session-chatbridge-01
- **createdAt**: 2026-09-15 04:34

## Description

The user wants the API to interact with lode: upgrade, restart and similar operations, based on
lode's SDK (https://github.com/dotns/lode/tree/main/sdks).

Findings: the SDK wraps `$LODE_DIR/state.json` — lode writes status (`current`, `last_good`,
`available`, `status`, `last_check`, `last_error`, `history`), the app requests `target`
(upgrade / downgrade / rollback), `restart_nonce` (restart) and `hold`, and reports `ready`. The Go
SDK is one stdlib file (`sdks/lode.go`, Unix-only through `flock`); the `github.com/dotns/lode/sdks`
module has no published versions. bkd copies the TypeScript SDK and exposes status, update to
latest, roll back and restart in its settings page through a thin service.

Acceptance (proposed, awaiting approval): see `docs/plan/20260915-0434-lode-supervisor-api.md`.

## ActiveForm

Adding lode supervisor operations to the API

## Dependencies

- **blocked by**: (none)
- **blocks**: (none)

## Notes

Plan: `docs/plan/20260915-0434-lode-supervisor-api.md`.
- complete: /v1/supervisor status, upgrade, rollback and restart over the copied lode SDK; readiness reported; System page card; Go, web and live-lode verification
