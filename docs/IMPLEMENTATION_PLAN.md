# Implementation plan

## Milestone 1 — Runnable foundation
- [x] Go module and executable entry point
- [x] Config/data directory
- [x] SQLite schema and repositories
- [x] Bubble Tea inbox/conversation shell
- [x] whatsmeow session store and QR pairing path
- [x] Text send adapter
- [ ] Run gofmt, go test and CI on Go 1.26

## Milestone 2 — Reliable read path
- [ ] Load chats and contacts from WhatsApp app state/history events
- [ ] Persist history sync batches
- [ ] Deduplicate history and live messages
- [ ] Persist before notifying UI
- [ ] Handle non-text messages and receipts

## Milestone 3 — Connection lifecycle
- [ ] Reconnect with bounded exponential backoff and jitter
- [ ] Distinguish logged-out, revoked and transient network states
- [ ] Add explicit logout and session deletion
- [ ] Add QR pairing state to TUI rather than stdout

## Milestone 4 — Core product
- [ ] Inbox unread counts, pin/archive
- [ ] Message search and query filters
- [ ] Reply/quote and reactions
- [ ] Group metadata and participant names
- [ ] Delivery/read receipts

## Milestone 5 — Rich media and distribution
- [ ] Media download/decryption and external open
- [ ] Storage quota and cleanup
- [ ] Encrypted backup and OS keychain integration
- [ ] Cross-platform builds and release automation
