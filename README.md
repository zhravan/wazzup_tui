# wazzup

Terminal WhatsApp client in Go. It talks to WhatsApp through [whatsmeow](https://github.com/tulir/whatsmeow), an unofficial multi-device library. This project is not affiliated with or endorsed by WhatsApp or Meta.

Linking an unofficial client can get an account restricted. Use a test account.

## Install

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/zhravan/wazzup_tui/main/install.sh | bash
```

The installer picks the OS and CPU, checks the SHA-256 checksum, and installs to `~/.local/bin`. Put that directory on `PATH`.

Pin a release:

```sh
curl -fsSL https://raw.githubusercontent.com/zhravan/wazzup_tui/main/install.sh -o install.sh
WAZZUP_VERSION=v0.1.0 bash install.sh
```

From source (Go 1.26+ and a C compiler for SQLite):

```sh
git clone https://github.com/zhravan/wazzup_tui.git
cd wazzup_tui
make install
```

Release binaries are built for Linux amd64, Linux arm64, and macOS arm64.

## Run

```sh
wazzup
```

On first launch, scan the QR code from WhatsApp → Linked Devices → Link a Device. Later launches reuse the saved session.

```text
wazzup                 inbox
wazzup --archived      include archived chats
wazzup --search TEXT   search the local message cache
wazzup --status        print the data directory and whether a session exists
wazzup --logout        unlink this device
wazzup --version       print the build version
```

## Keys

The window has two panes: chats on the left, the open chat on the right. Press `?` for the same list inside the app.

| Key | Action |
|---|---|
| ↑ / ↓ | Move the chat list, or select a message |
| ← / →, Tab | Switch pane |
| Enter | Write, send, or reply to the selected message |
| e | Reply to the selected message |
| r, /react | React to the selected message |
| p / d / o | Preview, download, or open the selected attachment |
| / , Ctrl+F | Find a chat by name |
| F4 | Search message text |
| Ctrl+N | Start a chat from contacts |
| Ctrl+P | Pin or unpin |
| Ctrl+A | Archive |
| F2 / F3 | Show archived or pinned chats |
| Esc | Clear input, cancel, or go back |
| Ctrl+C | Quit |

Composer commands: `/file PATH`, `/download`, `/open`.

Scroll to the top of a chat to load older messages. Page Up and Page Down move a page.

## Data

Files live in the OS config directory under `wazzup/`. Set `WAZZUP_DATA_DIR` to override it.

| Path | Contents |
|---|---|
| `wazzup.db` | Chats, messages, reactions |
| `whatsapp-session.db.enc` | Encrypted linked-device session, written when the process exits |
| `session.key` | Key for that session file |
| `downloads/` | Attachment cache, capped at 200 files or 200 MB, and files older than 14 days |

The directory is mode `0700`. Session files are mode `0600`. Do not commit, copy, or share `session.key` or the session database. Search runs only against the local database.

## Limits

- Text, replies, reactions, and common attachments work. Voice notes, polls, and calls do not.
- Older history depends on what the phone will send.
- The pairing QR is printed before the full-screen interface starts.
- A dropped connection reconnects. Logout and a replaced session are shown in the header and do not reconnect.
- There is no Wazzup server. Protocol changes in WhatsApp can break the client.

## Development

```sh
make test
make build
```

Pull request titles use [Conventional Commits](https://www.conventionalcommits.org/). A push to `main` tags the next version from those titles and publishes release binaries plus `checksums.txt`.

## License

MIT. See [LICENSE](LICENSE).
