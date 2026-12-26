# Wazzup TUI

A local-first, keyboard-driven WhatsApp companion for the terminal, written in Go.

> Wazzup uses whatsmeow, an unofficial WhatsApp Web multi-device protocol implementation. It is not affiliated with or endorsed by WhatsApp/Meta. Protocol changes may break compatibility. Use a test account if possible and follow WhatsApp's terms.

## Install

### macOS / Linux

Install the latest published release:

```sh
curl -fsSL https://raw.githubusercontent.com/zhravan/wazzup_tui/main/install.sh | bash
```

The installer detects OS/CPU architecture, downloads the matching release, verifies SHA-256, and installs to `~/.local/bin`. Ensure that directory is on PATH.

Pin a release:

```sh
curl -fsSL https://raw.githubusercontent.com/zhravan/wazzup_tui/main/install.sh -o install.sh\nWAZZUP_VERSION=v0.1.0 bash install.sh
```

### From source

Requires Go 1.26+ and a C toolchain for SQLite:

```sh
go install github.com/zhravan/wazzup_tui/cmd/wazzup@latest
```

Or:

```sh
git clone https://github.com/zhravan/wazzup_tui.git
cd wazzup_tui
make install
```

## First run

```sh
wazzup
```

Scan the QR shown in the terminal using WhatsApp > Linked Devices > Link a Device. The linked-device session is stored locally and reused on later launches.

## CLI

- `wazzup` — open terminal inbox
- `wazzup --status` — inspect local data/session presence
- `wazzup --search "phrase"` — search locally synchronized messages
- `wazzup --archived` — open archived conversations
- `wazzup --logout` — unlink this companion device
- `wazzup --version` — print build version

## Keyboard shortcuts

The inbox is two columns: conversations on the left, the open chat on the right. The status line shows the current mode. Press **?** for the full key list.

| Key | Action |
|---|---|
| ← / → | Switch between the chat list and the message pane |
| Tab / Shift+Tab | Cycle chats, messages, and the composer |
| ↑ / ↓ | Move chats, or select a message, depending on the focused pane |
| Page Up / Page Down | Scroll messages by a page |
| Type | Write a message |
| Enter | Send, start writing from the chat list, or reply to the selected message |
| e | Reply to the selected message |
| Esc | Clear the message box or return to the chat list |
| Ctrl+N | Start a new chat from contacts |
| / or Ctrl+F | Find a chat by name |
| ? or F1 | Help |
| F4 | Search message text |
| p / d / o | Preview, download, or open the selected message attachment |
| /react or r | Pick an emoji and react to the selected message |
| Ctrl+P | Pin or unpin the selected chat |
| Ctrl+A | Archive the selected chat |
| F2 | Show or hide archived chats |
| F3 | Show or hide pinned chats |
| F1 | Help |
| Ctrl+C | Quit |

## Features

- QR linked-device pairing, persistent session store, and reconnect after drops
- Live text messages, initial/history sync events, and older history on scroll
- Contact names and conversation metadata from history sync
- Local SQLite message cache and local message search
- Read receipts and delivery/read ticks on messages
- Incoming and outgoing reactions shown on the message
- Pin/archive and unread counters
- Conversation list with last-message preview, time, and unread, separate from contacts, with a new-chat picker
- Attachment preview, download, and open, with a capped download cache
- Text message sending
- Linux amd64/arm64 and macOS arm64 release binaries
- SHA-256 verified installer
- CI tests, builds and verifies `go install`

## Data and privacy

Application data is stored under the OS user config directory in `wazzup/` (override with `WAZZUP_DATA_DIR`). The directory is mode `0700`. The WhatsApp session database is encrypted at rest with a local `session.key`, and session files are mode `0600` while Wazzup is running. Never commit or share session files or the session key. Local message search does not upload content to a Wazzup server.

## Releases

Every push to `main` (the repository's default branch) calculates the next semantic version from Conventional Commits and publishes a GitHub Release with platform binaries and SHA-256 checksums.

Pull request titles must use Conventional Commits:

| Prefix | Version change |
|---|---|
| `feat:` | Minor |
| `fix:`, `perf:` | Patch |
| Any type with `!` or a `BREAKING CHANGE:` footer | Major |
| Other conventional types (`docs:`, `chore:`, `ci:`, etc.) | Patch fallback |

Examples: `feat: add message reactions`, `fix(storage): handle empty history`, `feat!: redesign local database`.

Use the PR title as the squash-merge commit message so the release workflow can determine the intended version. The release workflow creates a `vX.Y.Z` tag, builds Linux amd64/arm64 and macOS arm64 binaries, generates checksums, and publishes the release automatically.

## Development

```sh
go test ./...
go build ./cmd/wazzup
```

## License

MIT.
