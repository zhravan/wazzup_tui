# Architecture

One process. The terminal UI calls the application package. Only `internal/whatsapp` imports whatsmeow.

## Packages

- `cmd/wazzup` starts the process and parses flags.
- `internal/tui` is the Bubble Tea model. Update and View do not perform network calls.
- `internal/app` loads chats, sends messages, downloads attachments, and writes the local cache.
- `internal/domain` holds chat, message, reaction, and attachment records with no protocol types.
- `internal/whatsapp` connects, maps protocol events to domain events, and sends messages.
- `internal/storage` is the application SQLite database.
- `internal/config` finds the data directory and encrypts the session file at rest.

## Flow

Incoming event: whatsmeow → `internal/whatsapp` → domain event → SQLite → UI refresh.

Outgoing message: composer → `internal/app` → `internal/whatsapp` → WhatsApp, then a local sent row.

## Storage

The data directory is under the OS config directory, in `wazzup/`. `wazzup.db` is the application database. whatsmeow keeps its own SQLite session database beside it. On exit, that session file is encrypted to `whatsapp-session.db.enc` with `session.key`.

The application database uses WAL and one connection. A message is unique per `(chat_jid, id)`.

## Limits

QR pairing is printed on stdout before the alternate screen starts. History beyond the local cache is requested from the phone when the user scrolls to the top. A transient disconnect reconnects. Logout and a replaced session stop reconnecting and are shown in the header.
