<p align="center">
  <img src="logo.png" alt="wazzup" width="480">
</p>

<h1 align="center">wazzup</h1>

<p align="center">
Terminal WhatsApp client in Go, using the unofficial <a href="https://github.com/tulir/whatsmeow">whatsmeow</a> library. Not affiliated with WhatsApp or Meta.
</p>

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/zhravan/wazzup/main/install.sh | bash
```

Or from source (Go 1.26+ and a C compiler):

```sh
git clone https://github.com/zhravan/wazzup.git
cd wazzup
make install
```

## Run

```sh
wazzup
```

Scan the QR code with WhatsApp → Linked Devices → Link a Device. Press `?` for keys.

```text
wazzup --search TEXT
wazzup --status
wazzup --logout
wazzup --version
```

## Data

Stored in the OS config directory under `wazzup/` (`WAZZUP_DATA_DIR` overrides this). Do not share `session.key` or the session database.

## Development

```sh
make test
make build
```

Pull request titles use Conventional Commits.

## License

MIT
