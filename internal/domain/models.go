package domain

import "time"

type Chat struct {
 JID string
 Name string
 LastMessage string
 LastMessageAt time.Time
 Unread int
 Archived bool
 Pinned bool
}
type Message struct {
 ID string
 ChatJID string
 SenderJID string
 Body string
 Timestamp time.Time
 FromMe bool
 Status string
 Raw []byte
}
type Event struct {
 Chat *Chat
 Message *Message
 ReceiptIDs []string
 ReceiptChat string
 ReceiptSender string
 ReceiptStatus string
}
