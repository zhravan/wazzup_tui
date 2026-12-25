# Linked-device authentication

Wazzup uses whatsmeow as an unofficial WhatsApp Web multi-device protocol adapter.

## First login

1. Start Wazzup.
2. The adapter opens its SQLite-backed whatsmeow device store.
3. If no device identity exists, it requests the QR channel before connecting.
4. Wazzup renders each QR code in the terminal.
5. On the phone, open WhatsApp -> Linked Devices -> Link a Device and scan.
6. The library persists the linked-device identity and cryptographic state in its session database.
7. The application enters the inbox.

## Subsequent launches

If a device identity is already present, Wazzup attempts to connect using the saved device store. A QR should only be needed after logout, revocation, store loss or other invalidation.

## Security

- Never print QR payloads or session credentials in logs.
- Do not commit the session database.
- Keep the data directory private to the current OS user.
- Do not copy the session DB to another machine or share it.
- Logout/session deletion must be an explicit user action (not yet implemented).

## Caveats

This is an unofficial client integration and may break when WhatsApp changes its protocol. Linking an unofficial client can carry account and privacy risks. Use a test account if possible and do not treat this as an officially supported WhatsApp client.
