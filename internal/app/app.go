package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/zhravan/wazzup_tui/internal/domain"
	"github.com/zhravan/wazzup_tui/internal/storage"
	"github.com/zhravan/wazzup_tui/internal/whatsapp"
)

type Application struct {
	Store   *storage.Store
	WA      *whatsapp.Client
	DataDir string
}

func New(s *storage.Store, w *whatsapp.Client, dataDir string) *Application {
	return &Application{Store: s, WA: w, DataDir: dataDir}
}
func (a *Application) Start(ctx context.Context) error {
	_ = a.pruneDownloads()
	if err := a.WA.Connect(ctx); err != nil {
		return err
	}
	go a.syncDisplayNames(ctx)
	return nil
}
func (a *Application) DisplayName(jid string) string {
	if a == nil || a.WA == nil {
		return ""
	}
	return a.WA.ResolveLabel(jid)
}
func (a *Application) syncDisplayNames(ctx context.Context) {
	chats, err := a.Store.Chats(true)
	if err != nil {
		return
	}
	missing := make([]string, 0)
	for _, chat := range chats {
		if strings.TrimSpace(chat.Name) != "" {
			continue
		}
		if name := a.WA.ResolveLabel(chat.JID); name != "" {
			chat.Name = name
			_ = a.Store.UpsertChat(chat)
			a.WA.PublishChat(chat)
			continue
		}
		if strings.HasSuffix(chat.JID, "@lid") {
			missing = append(missing, chat.JID)
		}
	}
	for i := 0; i < len(missing); i += 40 {
		end := i + 40
		if end > len(missing) {
			end = len(missing)
		}
		_ = a.WA.FetchIdentity(ctx, missing[i:end])
		for _, jid := range missing[i:end] {
			if name := a.WA.ResolveLabel(jid); name != "" {
				chat := domain.Chat{JID: jid, Name: name}
				_ = a.Store.UpsertChat(chat)
				a.WA.PublishChat(chat)
			}
		}
	}
}
func (a *Application) Chats(archived bool) ([]domain.Chat, error) {
	chats, err := a.Store.Chats(archived)
	if err != nil {
		return nil, err
	}
	for i := range chats {
		if strings.TrimSpace(chats[i].Name) != "" {
			continue
		}
		if name := a.DisplayName(chats[i].JID); name != "" {
			chats[i].Name = name
			_ = a.Store.UpsertChat(chats[i])
		}
	}
	return chats, nil
}
func (a *Application) Contacts(ctx context.Context) ([]domain.Chat, error) {
	if a == nil || a.WA == nil {
		return nil, nil
	}
	return a.WA.ListContacts(ctx)
}
func (a *Application) StartChat(jid, name string) error {
	jid = strings.TrimSpace(jid)
	if jid == "" {
		return fmt.Errorf("chat is missing")
	}
	return a.Store.TouchChat(jid, strings.TrimSpace(name))
}
func (a *Application) Messages(jid string) ([]domain.Message, error) {
	return a.MessagesLimit(jid, 300)
}
func (a *Application) MessagesLimit(jid string, limit int) ([]domain.Message, error) {
	if limit <= 0 {
		limit = 300
	}
	return a.Store.Messages(jid, limit)
}
func (a *Application) MessageCount(jid string) (int, error) {
	return a.Store.MessageCount(jid)
}
func (a *Application) LoadOlder(ctx context.Context, jid string, oldest domain.Message, count int) error {
	if a == nil || a.WA == nil {
		return fmt.Errorf("WhatsApp is not connected")
	}
	if count <= 0 {
		count = 50
	}
	return a.WA.RequestHistory(ctx, jid, oldest, count)
}
func (a *Application) Send(ctx context.Context, jid, body string) error {
	body = strings.TrimSpace(body)
	if body == "" {
		return fmt.Errorf("message is empty")
	}
	id, err := a.WA.SendText(ctx, jid, body)
	if err != nil {
		return err
	}
	return a.Store.SaveMessage(domain.Message{ID: id, ChatJID: jid, SenderJID: "me", Body: body, Timestamp: domainNow(), FromMe: true, Status: "sent"})
}
func (a *Application) Reply(ctx context.Context, jid, body string, quoted domain.Message) error {
	body = strings.TrimSpace(body)
	if body == "" {
		return fmt.Errorf("message is empty")
	}
	if quoted.ID == "" {
		return a.Send(ctx, jid, body)
	}
	id, err := a.WA.SendReply(ctx, jid, body, quoted)
	if err != nil {
		return err
	}
	return a.Store.SaveMessage(domain.Message{ID: id, ChatJID: jid, SenderJID: "me", Body: body, Timestamp: domainNow(), FromMe: true, Status: "sent"})
}
func (a *Application) SendFile(ctx context.Context, jid, path, caption string) error {
	id, err := a.WA.SendFile(ctx, jid, path, caption)
	if err != nil {
		return err
	}
	return a.Store.SaveMessage(domain.Message{ID: id, ChatJID: jid, SenderJID: "me", Body: "[file] " + filepath.Base(path), Timestamp: domainNow(), FromMe: true, Status: "sent"})
}
func (a *Application) React(ctx context.Context, jid string, m domain.Message, emoji string) error {
	if err := a.WA.React(ctx, jid, m.SenderJID, m.ID, emoji); err != nil {
		return err
	}
	return a.Store.SaveReaction(domain.Reaction{ChatJID: jid, MessageID: m.ID, SenderJID: "me", Emoji: emoji})
}
func (a *Application) SaveReaction(r domain.Reaction) error {
	return a.Store.SaveReaction(r)
}
func (a *Application) Attachment(m domain.Message) (domain.Attachment, error) {
	return whatsapp.InspectAttachment(m.Raw)
}
func (a *Application) Download(ctx context.Context, m domain.Message) (string, error) {
	data, err := a.WA.DownloadAttachment(ctx, m.Raw)
	if err != nil {
		return "", err
	}
	dir := a.downloadDir()
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	name := m.ID + ".bin"
	if att, inspectErr := a.Attachment(m); inspectErr == nil && att.FileName != "" {
		name = att.FileName
	}
	if len(data) > maxDownloadFileBytes {
		return "", fmt.Errorf("attachment is larger than %d MB", maxDownloadFileBytes>>20)
	}
	path := filepath.Join(dir, safeFileName(m.ID, name))
	if err = os.WriteFile(path, data, 0600); err != nil {
		return "", err
	}
	_ = a.pruneDownloads()
	return path, nil
}
func (a *Application) OpenAttachment(ctx context.Context, m domain.Message) (string, error) {
	path, err := a.Download(ctx, m)
	if err != nil {
		return "", err
	}
	if err = openPath(path); err != nil {
		return path, err
	}
	return path, nil
}

const (
	maxDownloadFileBytes = 64 << 20
	maxDownloadCache     = 200 << 20
	maxDownloadFiles     = 200
	maxDownloadAge       = 14 * 24 * time.Hour
)

func (a *Application) downloadDir() string {
	if a != nil && strings.TrimSpace(a.DataDir) != "" {
		return filepath.Join(a.DataDir, "downloads")
	}
	return filepath.Join(os.TempDir(), "wazzup-downloads")
}

func (a *Application) pruneDownloads() error {
	return pruneDownloadDir(a.downloadDir(), time.Now())
}

type downloadFile struct {
	path    string
	size    int64
	modTime time.Time
}

func pruneDownloadDir(dir string, now time.Time) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	files := make([]downloadFile, 0, len(entries))
	var total int64
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if now.Sub(info.ModTime()) > maxDownloadAge {
			_ = os.Remove(path)
			continue
		}
		files = append(files, downloadFile{path: path, size: info.Size(), modTime: info.ModTime()})
		total += info.Size()
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].modTime.Before(files[j].modTime)
	})
	for len(files) > 0 && (len(files) > maxDownloadFiles || total > maxDownloadCache) {
		oldest := files[0]
		files = files[1:]
		_ = os.Remove(oldest.path)
		total -= oldest.size
	}
	return nil
}
func safeFileName(id, name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		if unicode.IsSpace(r) {
			return '_'
		}
		return r
	}, name)
	if name == "" || name == "." || name == ".." {
		name = "attachment.bin"
	}
	id = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '_'
	}, id)
	if id == "" {
		return name
	}
	return id + "-" + name
}
func openPath(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start()
}
func (a *Application) SaveIncoming(m domain.Message) error       { return a.Store.SaveMessage(m) }
func (a *Application) Search(q string) ([]domain.Message, error) { return a.Store.Search(q, 100) }
func (a *Application) MarkRead(ctx context.Context, jid string) error {
	msgs, err := a.Store.Messages(jid, 300)
	if err != nil {
		return err
	}
	ids := []string{}
	var sender string
	var latest = domainNow()
	for _, m := range msgs {
		if !m.FromMe && m.Status != "read" {
			ids = append(ids, m.ID)
			sender = m.SenderJID
			if m.Timestamp.After(latest) {
				latest = m.Timestamp
			}
		}
	}
	if len(ids) > 0 {
		if err := a.WA.MarkRead(ctx, jid, sender, ids, latest); err != nil {
			return err
		}
	}
	return a.Store.MarkRead(jid)
}
func (a *Application) Archive(jid string, v bool) error { return a.Store.SetArchived(jid, v) }
func (a *Application) Pin(jid string, v bool) error     { return a.Store.SetPinned(jid, v) }
func (a *Application) SaveChat(c domain.Chat) error     { return a.Store.UpsertChat(c) }
func (a *Application) SaveReceipt(chat, id, status string) error {
	return a.Store.SetStatus(chat, id, status)
}
