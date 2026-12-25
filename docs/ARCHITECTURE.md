# Architecture

Wazzup is a single-process, local-first terminal application. The UI depends on application use cases, not on the WhatsApp protocol library.

## Runtime layers

- TUI: Bubble Tea model/update/view; owns terminal state and navigation.
- Application: use cases for loading chats, reading messages and sending text.
- Domain: protocol-independent chat and message records.
- WhatsApp adapter: wraps whatsmeow and converts protocol events into domain messages.
- Storage: SQLite application database plus a separate whatsmeow device/session database.

## Data flow

Incoming protocol event -> adapter normalization -> application event channel -> SQLite persistence -> TUI refresh.

Outgoing text -> TUI composer -> application send use case -> adapter -> WhatsApp -> persist local sent record.

## Boundaries

The WhatsApp adapter is the only package allowed to import whatsmeow. Do not expose whatsmeow types outside that package. Keep network operations out of Bubble Tea Update and View methods.

## Storage

Application data is stored below the OS config directory in wazzup/. The app database stores locally synchronized chat/message data. The WhatsApp session database is sensitive and must be protected.

SQLite uses WAL and a single application DB connection to serialize writes. Message identity is unique per chat and message ID.

## Known current limitations

- Initial history sync and chat/contact enumeration are not implemented yet.
- Only text messages are normalized and displayed.
- The current QR flow is terminal-output based and occurs before the alternate-screen TUI starts.
- Automatic reconnect and session-revocation UX are not implemented yet.
- Session DB encryption is not yet implemented; filesystem permissions are the current baseline.
