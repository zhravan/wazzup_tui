# Data model

Application data is in `wazzup.db`. The linked-device session is a separate whatsmeow database. Do not query or change the whatsmeow schema from this project.

## chats

One row per chat JID.

| Column | Meaning |
|---|---|
| `jid` | Chat JID |
| `name` | Display name, when known |
| `last_message` | Preview used in the chat list |
| `last_message_at` | Unix seconds |
| `unread` | Unread count |
| `archived`, `pinned` | Local flags |

## messages

One row per message. Primary key is `(chat_jid, id)`.

| Column | Meaning |
|---|---|
| `sender_jid` | Sender, or `me` for messages sent here |
| `body` | Text, or a short label for an attachment |
| `timestamp` | Unix seconds |
| `from_me` | Sent from this device |
| `status` | `sent`, `delivered`, or `read` |
| `raw` | Original protobuf, used for downloads and replies |

`status` only moves forward: sent → delivered → read.

Search is a parameterized `LIKE` query on `body`. It does not leave the machine.

## reactions

One row per `(chat_jid, message_id, sender_jid)`. An empty emoji deletes that row. The UI groups the remaining emoji on the message.

## downloads

Downloaded files are written under `downloads/`. A single file is limited to 64 MB. The directory is pruned to 200 files, 200 MB, and 14 days.
