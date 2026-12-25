package whatsapp

import (
 "context"
 "fmt"
 "mime"
 "net/http"
 "os"
 "path/filepath"
 "strings"

 "google.golang.org/protobuf/proto"
 waProto "go.mau.fi/whatsmeow/proto/waE2E"
 "go.mau.fi/whatsmeow/types"
 "go.mau.fi/whatsmeow"
)

func (c *Client) SendFile(ctx context.Context, jid, path, caption string) (string, error) {
 data, err := os.ReadFile(path)
 if err != nil { return "", fmt.Errorf("read attachment: %w", err) }
 if len(data) == 0 { return "", fmt.Errorf("attachment is empty") }
 to, err := types.ParseJID(jid)
 if err != nil { return "", err }
 name := filepath.Base(path)
 contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
 if contentType == "" { contentType = http.DetectContentType(data) }
 uploaded, err := c.client.Upload(ctx, data, whatsmeow.MediaDocument)
 if err != nil { return "", fmt.Errorf("upload attachment: %w", err) }
 length := uploaded.FileLength
 url, directPath := uploaded.URL, uploaded.DirectPath
 message := &waProto.Message{DocumentMessage: &waProto.DocumentMessage{
  URL: &url, DirectPath: &directPath, Mimetype: &contentType,
  FileName: &name, FileLength: &length, MediaKey: uploaded.MediaKey,
  FileSHA256: uploaded.FileSHA256, FileEncSHA256: uploaded.FileEncSHA256,
  Caption: optionalString(caption),
 }}
 resp, err := c.client.SendMessage(ctx, to, message)
 if err != nil { return "", fmt.Errorf("send attachment: %w", err) }
 return string(resp.ID), nil
}

func optionalString(s string) *string { if s == "" { return nil }; return &s }

func (c *Client) DownloadAttachment(ctx context.Context, raw []byte) ([]byte, error) {
 if len(raw) == 0 { return nil, fmt.Errorf("message has no downloadable attachment data") }
 message := &waProto.Message{}
 if err := proto.Unmarshal(raw, message); err != nil { return nil, fmt.Errorf("decode message: %w", err) }
 data, err := c.client.DownloadAny(ctx, message)
 if err != nil { return nil, fmt.Errorf("download attachment: %w", err) }
 return data, nil
}

func (c *Client) React(ctx context.Context, chat, sender, messageID, emoji string) error {
 to, err := types.ParseJID(chat); if err != nil { return err }
 from := types.EmptyJID
 if sender == "me" { if c.client.Store.ID == nil { return fmt.Errorf("WhatsApp account is not connected") }; from = *c.client.Store.ID } else { from, err = types.ParseJID(sender); if err != nil { return err } }
 if strings.TrimSpace(emoji) == "" { return fmt.Errorf("reaction emoji is empty") }
 _, err = c.client.SendMessage(ctx, to, c.client.BuildReaction(to, from, types.MessageID(messageID), emoji))
 return err
}
