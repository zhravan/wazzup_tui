package whatsapp

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhravan/wazzup_tui/internal/domain"
	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

func (c *Client) SendFile(ctx context.Context, jid, path, caption string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read attachment: %w", err)
	}
	if len(data) == 0 {
		return "", fmt.Errorf("attachment is empty")
	}
	to, err := types.ParseJID(jid)
	if err != nil {
		return "", err
	}
	name := filepath.Base(path)
	contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	uploaded, err := c.client.Upload(ctx, data, whatsmeow.MediaDocument)
	if err != nil {
		return "", fmt.Errorf("upload attachment: %w", err)
	}
	length := uploaded.FileLength
	url, directPath := uploaded.URL, uploaded.DirectPath
	message := &waProto.Message{DocumentMessage: &waProto.DocumentMessage{
		URL: &url, DirectPath: &directPath, Mimetype: &contentType,
		FileName: &name, FileLength: &length, MediaKey: uploaded.MediaKey,
		FileSHA256: uploaded.FileSHA256, FileEncSHA256: uploaded.FileEncSHA256,
		Caption: optionalString(caption),
	}}
	resp, err := c.client.SendMessage(ctx, to, message)
	if err != nil {
		return "", fmt.Errorf("send attachment: %w", err)
	}
	return string(resp.ID), nil
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (c *Client) DownloadAttachment(ctx context.Context, raw []byte) ([]byte, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("message has no downloadable attachment data")
	}
	message := &waProto.Message{}
	if err := proto.Unmarshal(raw, message); err != nil {
		return nil, fmt.Errorf("decode message: %w", err)
	}
	data, err := c.client.DownloadAny(ctx, unwrapMessage(message))
	if err != nil {
		return nil, fmt.Errorf("download attachment: %w", err)
	}
	return data, nil
}

func InspectAttachment(raw []byte) (domain.Attachment, error) {
	if len(raw) == 0 {
		return domain.Attachment{}, fmt.Errorf("message has no attachment")
	}
	message := &waProto.Message{}
	if err := proto.Unmarshal(raw, message); err != nil {
		return domain.Attachment{}, fmt.Errorf("decode message: %w", err)
	}
	return attachmentFromMessage(unwrapMessage(message))
}

func attachmentFromMessage(m *waProto.Message) (domain.Attachment, error) {
	if m == nil {
		return domain.Attachment{}, fmt.Errorf("message has no attachment")
	}
	switch {
	case m.GetImageMessage() != nil:
		img := m.GetImageMessage()
		return domain.Attachment{Kind: "image", FileName: fileNameFor("image", img.GetMimetype(), ""), MimeType: img.GetMimetype(), Size: int64(img.GetFileLength()), Caption: img.GetCaption()}, nil
	case m.GetVideoMessage() != nil:
		vid := m.GetVideoMessage()
		return domain.Attachment{Kind: "video", FileName: fileNameFor("video", vid.GetMimetype(), ""), MimeType: vid.GetMimetype(), Size: int64(vid.GetFileLength()), Caption: vid.GetCaption()}, nil
	case m.GetAudioMessage() != nil:
		aud := m.GetAudioMessage()
		kind := "audio"
		if aud.GetPTT() {
			kind = "voice"
		}
		return domain.Attachment{Kind: kind, FileName: fileNameFor(kind, aud.GetMimetype(), ""), MimeType: aud.GetMimetype(), Size: int64(aud.GetFileLength()), Caption: aud.GetCaption()}, nil
	case m.GetDocumentMessage() != nil:
		doc := m.GetDocumentMessage()
		name := strings.TrimSpace(doc.GetFileName())
		if name == "" {
			name = strings.TrimSpace(doc.GetTitle())
		}
		return domain.Attachment{Kind: "document", FileName: fileNameFor("document", doc.GetMimetype(), name), MimeType: doc.GetMimetype(), Size: int64(doc.GetFileLength()), Caption: doc.GetCaption()}, nil
	case m.GetStickerMessage() != nil:
		stk := m.GetStickerMessage()
		return domain.Attachment{Kind: "sticker", FileName: fileNameFor("sticker", stk.GetMimetype(), ""), MimeType: stk.GetMimetype(), Size: int64(stk.GetFileLength())}, nil
	default:
		return domain.Attachment{}, fmt.Errorf("message has no attachment")
	}
}

func fileNameFor(kind, mimeType, name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if name != "" && name != "." && name != string(filepath.Separator) {
		return name
	}
	ext := extensionFor(mimeType, kind)
	return kind + ext
}

func extensionFor(mimeType, kind string) string {
	if mimeType != "" {
		if exts, err := mime.ExtensionsByType(mimeType); err == nil && len(exts) > 0 {
			return exts[0]
		}
		switch mimeType {
		case "image/jpeg":
			return ".jpg"
		case "image/png":
			return ".png"
		case "image/webp":
			return ".webp"
		case "video/mp4":
			return ".mp4"
		case "audio/ogg", "audio/ogg; codecs=opus":
			return ".ogg"
		case "audio/mpeg":
			return ".mp3"
		case "application/pdf":
			return ".pdf"
		}
	}
	switch kind {
	case "image":
		return ".jpg"
	case "video":
		return ".mp4"
	case "audio", "voice":
		return ".ogg"
	case "sticker":
		return ".webp"
	default:
		return ".bin"
	}
}

func unwrapMessage(m *waProto.Message) *waProto.Message {
	if m == nil {
		return nil
	}
	if inner := m.GetEphemeralMessage().GetMessage(); inner != nil {
		return unwrapMessage(inner)
	}
	if inner := m.GetViewOnceMessage().GetMessage(); inner != nil {
		return unwrapMessage(inner)
	}
	if inner := m.GetViewOnceMessageV2().GetMessage(); inner != nil {
		return unwrapMessage(inner)
	}
	if inner := m.GetDocumentWithCaptionMessage().GetMessage(); inner != nil {
		return unwrapMessage(inner)
	}
	return m
}

func (c *Client) React(ctx context.Context, chat, sender, messageID, emoji string) error {
	to, err := types.ParseJID(chat)
	if err != nil {
		return err
	}
	from := types.EmptyJID
	if sender == "me" {
		if c.client.Store.ID == nil {
			return fmt.Errorf("WhatsApp account is not connected")
		}
		from = *c.client.Store.ID
	} else {
		from, err = types.ParseJID(sender)
		if err != nil {
			return err
		}
	}
	if strings.TrimSpace(emoji) == "" {
		return fmt.Errorf("reaction emoji is empty")
	}
	_, err = c.client.SendMessage(ctx, to, c.client.BuildReaction(to, from, types.MessageID(messageID), emoji))
	return err
}
