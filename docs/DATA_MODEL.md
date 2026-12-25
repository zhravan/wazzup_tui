# Data model

## chats

One row per chat JID. Stores the display label, last message preview/time, unread count and local pinned/archived flags.

## messages

One row per message, keyed by (chat_jid, message_id). Stores sender JID, text or attachment placeholder, protocol timestamp, direction and delivery/read state.

Message search uses parameterized SQLite LIKE queries over locally cached message bodies. It is intentionally local and does not upload content to a server.

## WhatsApp session store

Managed by whatsmeow in a separate SQLite database. Do not query or mutate its internal schema directly; use the library's device store APIs.
