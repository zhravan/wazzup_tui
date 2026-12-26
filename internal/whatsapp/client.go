package whatsapp

import (
	"context"
	"fmt"
	"github.com/mdp/qrterminal/v3"
	"github.com/zhravan/wazzup_tui/internal/config"
	"github.com/zhravan/wazzup_tui/internal/domain"
	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
	"os"
	"strings"
	"sync"
	"time"
)

type Client struct {
	client     *whatsmeow.Client
	container  *sqlstore.Container
	events     chan domain.Event
	once       sync.Once
	sessionDB  string
	sessionKey []byte
}

func New(ctx context.Context, cfg config.Config) (*Client, error) {
	if err := config.EnsurePrivateDir(cfg.DataDir); err != nil {
		return nil, fmt.Errorf("protect WhatsApp data directory: %w", err)
	}
	key, err := config.SessionKey(cfg.DataDir)
	if err != nil {
		return nil, fmt.Errorf("load WhatsApp session key: %w", err)
	}
	if err = config.UnsealSession(cfg.SessionDB, key); err != nil {
		return nil, fmt.Errorf("unlock WhatsApp session store: %w", err)
	}
	db, err := sqlstore.New(ctx, "sqlite3", "file:"+cfg.SessionDB+"?_foreign_keys=on&_journal_mode=WAL", nil)
	if err != nil {
		return nil, fmt.Errorf("open WhatsApp session store: %w", err)
	}
	if err = config.RestrictSQLite(cfg.SessionDB); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("restrict WhatsApp session store: %w", err)
	}
	device, err := db.GetFirstDevice(ctx)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	c := whatsmeow.NewClient(device, nil)
	c.EnableAutoReconnect = true
	out := &Client{client: c, container: db, events: make(chan domain.Event, 8192), sessionDB: cfg.SessionDB, sessionKey: key}
	c.AddEventHandler(func(evt any) {
		switch e := evt.(type) {
		case *events.Connected, *events.KeepAliveRestored:
			out.publishConnection("connected")
		case *events.Disconnected, *events.KeepAliveTimeout:
			out.publishConnection("offline")
			go out.reconnect()
		case *events.LoggedOut:
			out.publishConnection("logged out")
		case *events.StreamReplaced:
			out.publishConnection("revoked")
		case *events.ConnectFailure:
			if e.Reason.IsLoggedOut() {
				out.publishConnection("logged out")
			} else {
				out.publishConnection("offline")
				go out.reconnect()
			}
		case *events.TemporaryBan, *events.ClientOutdated:
			out.publishConnection("revoked")
		case *events.Message:
			if e.Message == nil {
				return
			}
			if reaction := reactionFromEvent(e); reaction != nil {
				out.events <- domain.Event{Reaction: reaction}
				return
			}
			body := messageText(unwrapMessage(e.Message))
			if body == "" {
				return
			}
			raw, _ := proto.Marshal(e.Message)
			chatJID := e.Info.Chat.String()
			if name := out.chatNameForEvent(chatJID, e.Info.Sender.String(), e.Info.PushName, e.Info.IsFromMe, e.Info.IsGroup); name != "" {
				out.events <- domain.Event{Chat: &domain.Chat{JID: chatJID, Name: name}}
			}
			out.events <- domain.Event{Message: &domain.Message{ID: string(e.Info.ID), ChatJID: chatJID, SenderJID: e.Info.Sender.String(), Body: body, Timestamp: e.Info.Timestamp, FromMe: e.Info.IsFromMe, Status: "received", Raw: raw}}
		case *events.HistorySync:
			if e.Data == nil {
				return
			}
			for _, conv := range e.Data.GetConversations() {
				jid := conv.GetID()
				name := strings.TrimSpace(conv.GetName())
				if name == "" {
					name = out.ResolveLabel(jid)
				}
				out.events <- domain.Event{Chat: &domain.Chat{JID: jid, Name: name, Unread: int(conv.GetUnreadCount())}}
				for _, entry := range conv.GetMessages() {
					web := entry.GetMessage()
					if web == nil || web.GetKey() == nil {
						continue
					}
					key := web.GetKey()
					if reaction := reactionFromHistory(jid, key.GetParticipant(), key.GetFromMe(), web.GetMessage()); reaction != nil {
						out.events <- domain.Event{Reaction: reaction}
						continue
					}
					body := messageText(unwrapMessage(web.GetMessage()))
					if body == "" {
						continue
					}
					raw, _ := proto.Marshal(web.GetMessage())
					sender := key.GetParticipant()
					if sender == "" {
						sender = jid
					}
					out.events <- domain.Event{Message: &domain.Message{ID: key.GetID(), ChatJID: jid, SenderJID: sender, Body: body, Timestamp: time.Unix(int64(web.GetMessageTimestamp()), 0), FromMe: key.GetFromMe(), Status: "received", Raw: raw}}
				}
			}
		case *events.Receipt:
			status := receiptStatus(e.Type)
			if status == "" {
				break
			}
			for _, id := range e.MessageIDs {
				out.events <- domain.Event{ReceiptIDs: []string{string(id)}, ReceiptChat: e.Chat.String(), ReceiptSender: e.Sender.String(), ReceiptStatus: status}
			}
		}
	})
	return out, nil
}
func messageText(m *waProto.Message) string {
	if m == nil {
		return ""
	}
	if v := m.GetConversation(); v != "" {
		return v
	}
	if v := m.GetExtendedTextMessage().GetText(); v != "" {
		return v
	}
	if att, err := attachmentFromMessage(m); err == nil {
		label := "[" + att.Kind + "]"
		if att.FileName != "" && att.Kind == "document" {
			label += " " + att.FileName
		}
		if att.Caption != "" {
			return label + " " + att.Caption
		}
		if att.Kind != "document" {
			return label + " attachment"
		}
		return label
	}
	return ""
}
func reactionFromEvent(e *events.Message) *domain.Reaction {
	if e == nil {
		return nil
	}
	return reactionFromHistory(e.Info.Chat.String(), e.Info.Sender.String(), e.Info.IsFromMe, e.Message)
}
func reactionFromHistory(chatJID, sender string, fromMe bool, msg *waProto.Message) *domain.Reaction {
	reaction := unwrapMessage(msg).GetReactionMessage()
	if reaction == nil || reaction.GetKey() == nil || reaction.GetKey().GetID() == "" {
		return nil
	}
	if sender == "" {
		sender = chatJID
	}
	if fromMe {
		sender = "me"
	}
	return &domain.Reaction{
		ChatJID:   chatJID,
		MessageID: reaction.GetKey().GetID(),
		SenderJID: sender,
		Emoji:     reaction.GetText(),
	}
}
func receiptStatus(t types.ReceiptType) string {
	switch t {
	case types.ReceiptTypeDelivered:
		return "delivered"
	case types.ReceiptTypeRead, types.ReceiptTypePlayed:
		return "read"
	default:
		return ""
	}
}
func (c *Client) Events() <-chan domain.Event { return c.events }
func (c *Client) publishConnection(state string) {
	if c == nil {
		return
	}
	select {
	case c.events <- domain.Event{Connection: state}:
	default:
	}
}
func (c *Client) reconnect() {
	if c == nil || c.client == nil || c.client.IsConnected() || !c.IsLoggedIn() {
		return
	}
	_ = c.client.Connect()
}
func (c *Client) PublishChat(chat domain.Chat) {
	if c == nil {
		return
	}
	select {
	case c.events <- domain.Event{Chat: &chat}:
	default:
	}
}
func (c *Client) IsLoggedIn() bool { return c.client.Store.ID != nil }
func (c *Client) Connect(ctx context.Context) error {
	if !c.IsLoggedIn() {
		qr, err := c.client.GetQRChannel(ctx)
		if err != nil {
			return err
		}
		if err = c.client.Connect(); err != nil {
			return err
		}
		for {
			select {
			case <-ctx.Done():
				c.client.Disconnect()
				return ctx.Err()
			case evt, ok := <-qr:
				if !ok {
					return nil
				}
				switch evt.Event {
				case "code":
					fmt.Println("\nScan with WhatsApp > Linked Devices > Link a Device")
					qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
				case "success":
					fmt.Println("WhatsApp linked successfully; waiting for connection.")
				case "timeout":
					fmt.Println("QR expired; waiting for refresh...")
				case "err":
					return fmt.Errorf("WhatsApp QR pairing failed")
				}
			}
		}
	}
	return c.client.Connect()
}
func (c *Client) SendText(ctx context.Context, jid, body string) (string, error) {
	to, err := types.ParseJID(jid)
	if err != nil {
		return "", err
	}
	resp, err := c.client.SendMessage(ctx, to, &waProto.Message{Conversation: &body})
	if err != nil {
		return "", err
	}
	return string(resp.ID), nil
}
func (c *Client) SendReply(ctx context.Context, jid, body string, quoted domain.Message) (string, error) {
	to, err := types.ParseJID(jid)
	if err != nil {
		return "", err
	}
	quotedMsg := &waProto.Message{}
	if len(quoted.Raw) > 0 {
		if err = proto.Unmarshal(quoted.Raw, quotedMsg); err != nil {
			quotedMsg = &waProto.Message{Conversation: &quoted.Body}
		}
	} else {
		quotedMsg.Conversation = &quoted.Body
	}
	participant := quoted.SenderJID
	if quoted.FromMe || quoted.SenderJID == "me" {
		if c.client.Store.ID == nil {
			return "", fmt.Errorf("WhatsApp account is not connected")
		}
		participant = c.client.Store.ID.ToNonAD().String()
	}
	stanzaID := quoted.ID
	remote := jid
	text := body
	resp, err := c.client.SendMessage(ctx, to, &waProto.Message{
		ExtendedTextMessage: &waProto.ExtendedTextMessage{
			Text: &text,
			ContextInfo: &waProto.ContextInfo{
				StanzaID:      &stanzaID,
				Participant:   &participant,
				QuotedMessage: quotedMsg,
				RemoteJID:     &remote,
			},
		},
	})
	if err != nil {
		return "", err
	}
	return string(resp.ID), nil
}
func (c *Client) RequestHistory(ctx context.Context, chatJID string, oldest domain.Message, count int) error {
	chat, err := types.ParseJID(chatJID)
	if err != nil {
		return err
	}
	sender := chat
	if oldest.SenderJID != "" && oldest.SenderJID != "me" {
		if parsed, parseErr := types.ParseJID(oldest.SenderJID); parseErr == nil {
			sender = parsed
		}
	}
	if count <= 0 {
		count = 50
	}
	info := &types.MessageInfo{
		MessageSource: types.MessageSource{
			Chat:     chat,
			Sender:   sender,
			IsFromMe: oldest.FromMe,
			IsGroup:  chat.Server == types.GroupServer,
		},
		ID:        types.MessageID(oldest.ID),
		Timestamp: oldest.Timestamp,
	}
	_, err = c.client.SendPeerMessage(ctx, c.client.BuildHistorySyncRequest(info, count))
	return err
}
func (c *Client) MarkRead(ctx context.Context, chat, sender string, ids []string, at time.Time) error {
	to, err := types.ParseJID(chat)
	if err != nil {
		return err
	}
	from := types.EmptyJID
	if sender != "" {
		from, err = types.ParseJID(sender)
		if err != nil {
			return err
		}
	}
	parsed := make([]types.MessageID, 0, len(ids))
	for _, id := range ids {
		parsed = append(parsed, types.MessageID(id))
	}
	return c.client.MarkRead(ctx, parsed, at, to, from)
}
func (c *Client) Logout(ctx context.Context) error { return c.client.Logout(ctx) }
func (c *Client) Close() error {
	var sealErr error
	c.once.Do(func() {
		c.client.Disconnect()
		_ = c.container.Close()
		close(c.events)
		if len(c.sessionKey) > 0 && c.sessionDB != "" {
			sealErr = config.SealSession(c.sessionDB, c.sessionKey)
		}
	})
	return sealErr
}
