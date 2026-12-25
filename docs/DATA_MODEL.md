# Data model

## chats

One row per chat JID. Stores a local display label, last known message preview/time and unread count.

## messages

One row per message, keyed by (chat_jid, message_id). Stores sender JID, text body, protocol timestamp, direction and local delivery state.

## messages_fts

SQLite FTS5 index for local text search. It is a local index, not a WhatsApp server search.

## WhatsApp session store

Managed by whatsmeow in a separate SQLite database. Do not query or mutate its internal schema directly; use the library's device store APIs.
