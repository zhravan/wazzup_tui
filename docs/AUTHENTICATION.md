# Linked-device login

Wazzup uses whatsmeow. It is not an official WhatsApp client.

## First login

1. Run `wazzup`.
2. The client opens the whatsmeow session database.
3. If no device identity exists, it requests a QR code and prints it in the terminal.
4. On the phone: WhatsApp → Linked Devices → Link a Device.
5. whatsmeow stores the linked-device keys in the session database.
6. The inbox opens.

## Later launches

If a device identity is already stored, the client connects with it. A new QR is needed after `wazzup --logout`, after the phone removes the device, or if the session files are deleted.

## Disconnects

A dropped socket is labeled `Offline, reconnecting` and the client connects again. `Logged out` means the device was unpaired. `Session revoked` means another client replaced this session, or the server rejected it. Those last two states do not reconnect.

## Files

- Keep the data directory private to the current user.
- Do not print QR payloads or session keys in logs.
- Do not commit `whatsapp-session.db`, `whatsapp-session.db.enc`, or `session.key`.
- Do not copy the session to another machine.
- `wazzup --logout` is the way to unlink this device. Closing the terminal only encrypts the session file.
