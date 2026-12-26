package storage

import (
	"github.com/zhravan/wazzup_tui/internal/domain"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveMessageDeduplicatesAndIndexes(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	m := domain.Message{ID: "m1", ChatJID: "123@s.whatsapp.net", SenderJID: "123@s.whatsapp.net", Body: "hello from wazzup", Timestamp: time.Unix(1700000000, 0), Status: "received"}
	if err = s.SaveMessage(m); err != nil {
		t.Fatal(err)
	}
	if err = s.SaveMessage(m); err != nil {
		t.Fatal(err)
	}
	chats, err := s.Chats(false)
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) != 1 || chats[0].Unread != 1 {
		t.Fatalf("expected one unread chat, got %#v", chats)
	}
	msgs, err := s.Search("hello", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].ID != "m1" {
		t.Fatalf("expected one indexed message, got %#v", msgs)
	}
}
func TestArchivePinAndMarkRead(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.SaveMessage(domain.Message{ID: "m1", ChatJID: "c1", SenderJID: "c1", Body: "hello", Timestamp: time.Unix(1700000000, 0), Status: "received"}); err != nil {
		t.Fatal(err)
	}
	if err = s.UpsertChat(domain.Chat{JID: "c1", Name: "Test"}); err != nil {
		t.Fatal(err)
	}
	if err = s.SetPinned("c1", true); err != nil {
		t.Fatal(err)
	}
	if err = s.SetArchived("c1", true); err != nil {
		t.Fatal(err)
	}
	active, _ := s.Chats(false)
	all, _ := s.Chats(true)
	if len(active) != 0 || len(all) != 1 || !all[0].Pinned || !all[0].Archived {
		t.Fatalf("unexpected chat state: %#v %#v", active, all)
	}
	if err = s.MarkRead("c1"); err != nil {
		t.Fatal(err)
	}
}
func TestChatsHideContactsWithoutConversation(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.UpsertChat(domain.Chat{JID: "contact@s.whatsapp.net", Name: "Only A Contact"}); err != nil {
		t.Fatal(err)
	}
	if err = s.SaveMessage(domain.Message{ID: "m1", ChatJID: "chat@s.whatsapp.net", SenderJID: "chat@s.whatsapp.net", Body: "hello", Timestamp: time.Unix(1700000000, 0), Status: "received"}); err != nil {
		t.Fatal(err)
	}
	chats, err := s.Chats(false)
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) != 1 || chats[0].JID != "chat@s.whatsapp.net" {
		t.Fatalf("expected only conversations, got %#v", chats)
	}
	if err = s.TouchChat("new@s.whatsapp.net", "New Person"); err != nil {
		t.Fatal(err)
	}
	chats, err = s.Chats(false)
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) != 2 {
		t.Fatalf("expected started chat to appear, got %#v", chats)
	}
}

func TestMessagesLimitCanLoadOlderHistory(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	jid := "123@s.whatsapp.net"
	for i := 0; i < 5; i++ {
		msg := domain.Message{
			ID:        "m" + string(rune('1'+i)),
			ChatJID:   jid,
			SenderJID: jid,
			Body:      "message",
			Timestamp: time.Unix(1700000000+int64(i), 0),
			Status:    "received",
		}
		if err = s.SaveMessage(msg); err != nil {
			t.Fatal(err)
		}
	}
	count, err := s.MessageCount(jid)
	if err != nil {
		t.Fatal(err)
	}
	if count != 5 {
		t.Fatalf("expected 5 stored messages, got %d", count)
	}
	latest, err := s.Messages(jid, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(latest) != 2 || latest[0].ID != "m4" || latest[1].ID != "m5" {
		t.Fatalf("expected the latest two messages, got %#v", latest)
	}
	older, err := s.Messages(jid, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(older) != 5 || older[0].ID != "m1" {
		t.Fatalf("expected older history when the limit grows, got %#v", older)
	}
}

func TestReactionsAndReceiptStatus(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	jid := "123@s.whatsapp.net"
	msg := domain.Message{ID: "m1", ChatJID: jid, SenderJID: "me", Body: "hello", Timestamp: time.Unix(1700000000, 0), FromMe: true, Status: "sent"}
	if err = s.SaveMessage(msg); err != nil {
		t.Fatal(err)
	}
	if err = s.SaveReaction(domain.Reaction{ChatJID: jid, MessageID: "m1", SenderJID: "me", Emoji: "👍"}); err != nil {
		t.Fatal(err)
	}
	if err = s.SaveReaction(domain.Reaction{ChatJID: jid, MessageID: "m1", SenderJID: jid, Emoji: "👍"}); err != nil {
		t.Fatal(err)
	}
	if err = s.SetStatus(jid, "m1", ""); err != nil {
		t.Fatal(err)
	}
	if err = s.SetStatus(jid, "m1", "read"); err != nil {
		t.Fatal(err)
	}
	if err = s.SetStatus(jid, "m1", "delivered"); err != nil {
		t.Fatal(err)
	}
	msgs, err := s.Messages(jid, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 {
		t.Fatalf("expected one message, got %#v", msgs)
	}
	if msgs[0].Status != "read" {
		t.Fatalf("expected read status to stick, got %q", msgs[0].Status)
	}
	if msgs[0].Reactions != "👍 2" {
		t.Fatalf("expected grouped reactions, got %q", msgs[0].Reactions)
	}
}
