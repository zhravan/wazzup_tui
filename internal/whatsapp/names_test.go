package whatsapp

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestBestContactNamePrefersSavedName(t *testing.T) {
	got := bestContactName(types.ContactInfo{
		FullName:     "Ranjith LP",
		FirstName:    "Ranjith",
		BusinessName: "Shop",
		PushName:     "ranjith",
	})
	if got != "Ranjith LP" {
		t.Fatalf("expected saved full name, got %q", got)
	}
}

func TestBestContactNameFallsBackToPushName(t *testing.T) {
	got := bestContactName(types.ContactInfo{PushName: "Shweta"})
	if got != "Shweta" {
		t.Fatalf("expected push name fallback, got %q", got)
	}
}

func TestPhoneLabel(t *testing.T) {
	jid := types.JID{User: "919449669253", Server: types.DefaultUserServer}
	if got := phoneLabel(jid); got != "+919449669253" {
		t.Fatalf("expected phone label, got %q", got)
	}
	lid := types.JID{User: "143555087605836", Server: types.HiddenUserServer}
	if got := phoneLabel(lid); got != "" {
		t.Fatalf("LID should not be shown as a phone number, got %q", got)
	}
}
