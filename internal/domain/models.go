package domain

import "time"

type Chat struct {
 JID string
 Name string
 LastMessage string
 LastMessageAt time.Time
 Unread int
}

type Message struct {
 ID string
 ChatJID string
 SenderJID string
 Body string
 Timestamp time.Time
 FromMe bool
 Status string
}
