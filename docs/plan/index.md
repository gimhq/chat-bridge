# chat-bridge - Plan Index

> Updated: 2026-09-13

## Usage

Each plan is a single line linking to its detail file. All detailed information lives in `docs/plan/<timestamp>-<feature-slug>.md`.

### Format

- [ ] [**20260907-1440-add-endpoint Add endpoint**](20260907-1440-add-endpoint.md) `YYYY-MM-DD`

### Status Markers

| Marker | Meaning |
|--------|---------|
| `[ ]`  | Draft / Pending review |
| `[-]`  | Approved / Implementing |
| `[x]`  | Completed |
| `[~]`  | Rejected / Abandoned |
| `[d]`  | Deleted detail file; index entry retained |

### Rules

- Only update the checkbox marker; never delete the line or change its other content. If the detail file is deleted, mark the entry `[d]`.
- Record change history and deletion reasons in `docs/changelog.md`; update affected task and plan references.
- New plans append to the end.
- See each `<timestamp>-<feature-slug>.md` for full details, except `[d]` entries whose files have been deleted; consult `docs/changelog.md` for their history.

---

## Plans
- [x] [**20260913-0151-telegram-matrix-hardening Harden the Telegram and Matrix adapters**](20260913-0151-telegram-matrix-hardening.md) `2026-09-13`
- [x] [**20260913-0252-bridgev2-host-signal Host mautrix bridgev2 network connectors; spike with Signal**](20260913-0252-bridgev2-host-signal.md) `2026-09-13`
- [-] [**20260913-0530-api-framework-completion Complete the bridge API framework against api.md**](20260913-0530-api-framework-completion.md) `2026-09-13`
- [x] [**20260913-1903-web-ui-and-requests Embedded web UI; requests (invites, calls)**](20260913-1903-web-ui-and-requests.md) `2026-09-13`
- [x] [**20260913-2243-whatsapp-lid-and-new-types WhatsApp: one identity per user (LID); newer message types**](20260913-2243-whatsapp-lid-and-new-types.md) `2026-09-13`
- [x] [**20260913-2319-telegram-bridgev2-connector Host mautrix-telegram's bridgev2 connector alongside the gotd adapter**](20260913-2319-telegram-bridgev2-connector.md) `2026-09-13`
- [x] [**20260914-0206-contact-detail Contact detail page: everything about one contact**](20260914-0206-contact-detail.md) `2026-09-14`
- [x] [**20260915-0409-unified-data-dir One root directory for config, data, logs and temp files**](20260915-0409-unified-data-dir.md) `2026-09-15`
- [x] [**20260915-0434-lode-supervisor-api Upgrade, roll back and restart through lode from the API**](20260915-0434-lode-supervisor-api.md) `2026-09-15`
- [x] [**20261003-1652-pma-go-alignment Align with the pma-go baseline: lint to green, comments, API spec sync**](20261003-1652-pma-go-alignment.md) `2026-10-03`
- [x] [**20261003-1654-scoped-tokens Scoped API tokens: limit a token to chosen contacts and chats**](20261003-1654-scoped-tokens.md) `2026-10-03`
- [x] [**20261003-1744-token-read-only-and-resolve Scoped tokens: read-only switch; start a chat with an allowed contact**](20261003-1744-token-read-only-and-resolve.md) `2026-10-03`
- [x] [**20261014-0456-message-buttons Inline buttons on sent messages, and button presses as events**](20261014-0456-message-buttons.md) `2026-10-14`
- [x] [**20261014-2219-weekly-deps-release Weekly upstream dependency update and patch release**](20261014-2219-weekly-deps-release.md) `2026-10-14`
