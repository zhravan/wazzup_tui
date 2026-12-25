# Wazzup TUI

A local-first, keyboard-driven WhatsApp companion for the terminal.

> **Status:** Early development. This project uses an unofficial WhatsApp Web multi-device protocol implementation. It is not affiliated with or endorsed by WhatsApp/Meta. Use at your own risk and follow WhatsApp's terms.

## Goals

- Pair a linked device using a terminal-rendered QR code.
- Persist the linked-device session locally.
- Read synchronized conversations and incoming messages.
- Search locally stored message history.
- Send text messages and track delivery updates.
- Keep the terminal UI independent of the WhatsApp protocol adapter.

## Requirements

- Go 1.23+
- A WhatsApp account that can link another device
- A terminal with UTF-8 support

## Build

```sh
go mod tidy
go build -o bin/wazzup ./cmd/wazzup
./bin/wazzup
```

## Current implementation status

The initial scaffold establishes the application boundaries, local persistence, CLI/TUI shell, and protocol adapter seam. WhatsApp protocol operations are being implemented against a pinned `whatsmeow` dependency and must be validated with a real linked device.

## Data and privacy

Application data is stored under the OS user config/data directory. The WhatsApp device store contains sensitive authentication material. Restrict access to the data directory and never share it. Message content is stored locally in SQLite. Do not use this project on a shared or untrusted machine.

## License

MIT. See [LICENSE](LICENSE).
