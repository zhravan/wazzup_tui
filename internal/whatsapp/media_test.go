package whatsapp

import (
	"testing"

	waProto "go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

func TestInspectAttachmentReadsDocumentName(t *testing.T) {
	name := "notes.pdf"
	mime := "application/pdf"
	caption := "meeting notes"
	size := uint64(2048)
	raw, err := proto.Marshal(&waProto.Message{DocumentMessage: &waProto.DocumentMessage{
		FileName:   &name,
		Mimetype:   &mime,
		Caption:    &caption,
		FileLength: &size,
	}})
	if err != nil {
		t.Fatal(err)
	}
	att, err := InspectAttachment(raw)
	if err != nil {
		t.Fatal(err)
	}
	if att.Kind != "document" || att.FileName != "notes.pdf" || att.Caption != "meeting notes" || att.Size != 2048 {
		t.Fatalf("unexpected attachment: %#v", att)
	}
}
