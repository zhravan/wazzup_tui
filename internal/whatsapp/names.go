package whatsapp

import (
	"context"
	"strings"

	"go.mau.fi/whatsmeow/types"
)

func bestContactName(info types.ContactInfo) string {
	for _, value := range []string{info.FullName, info.FirstName, info.BusinessName, info.PushName} {
		if name := strings.TrimSpace(value); name != "" {
			return name
		}
	}
	return ""
}

func phoneLabel(jid types.JID) string {
	if jid.User == "" || jid.Server != types.DefaultUserServer {
		return ""
	}
	return "+" + jid.User
}

func (c *Client) contactName(ctx context.Context, jid types.JID) string {
	if c == nil || c.client == nil || c.client.Store == nil || c.client.Store.Contacts == nil {
		return ""
	}
	info, err := c.client.Store.Contacts.GetContact(ctx, jid)
	if err != nil {
		return ""
	}
	return bestContactName(info)
}

func (c *Client) phoneJID(ctx context.Context, jid types.JID) types.JID {
	if jid.Server == types.DefaultUserServer {
		return jid
	}
	if jid.Server != types.HiddenUserServer || c == nil || c.client == nil || c.client.Store == nil || c.client.Store.LIDs == nil {
		return types.JID{}
	}
	pn, err := c.client.Store.LIDs.GetPNForLID(ctx, jid)
	if err != nil {
		return types.JID{}
	}
	return pn
}

// ResolveName returns the best saved, business, or push name for a chat or sender.
func (c *Client) ResolveName(jid string) string {
	parsed, err := types.ParseJID(jid)
	if err != nil {
		return ""
	}
	ctx := context.Background()
	if name := c.contactName(ctx, parsed); name != "" {
		return name
	}
	if pn := c.phoneJID(ctx, parsed); !pn.IsEmpty() {
		if name := c.contactName(ctx, pn); name != "" {
			return name
		}
	}
	return ""
}

// ResolveLabel returns a contact name when known, otherwise a phone number.
func (c *Client) ResolveLabel(jid string) string {
	if name := c.ResolveName(jid); name != "" {
		return name
	}
	parsed, err := types.ParseJID(jid)
	if err != nil {
		return ""
	}
	if label := phoneLabel(parsed); label != "" {
		return label
	}
	if pn := c.phoneJID(context.Background(), parsed); !pn.IsEmpty() {
		return phoneLabel(pn)
	}
	return ""
}

func (c *Client) FetchIdentity(ctx context.Context, jids []string) error {
	if c == nil || c.client == nil || len(jids) == 0 {
		return nil
	}
	parsed := make([]types.JID, 0, len(jids))
	for _, raw := range jids {
		jid, err := types.ParseJID(raw)
		if err != nil {
			continue
		}
		parsed = append(parsed, jid)
	}
	if len(parsed) == 0 {
		return nil
	}
	_, err := c.client.GetUserInfo(ctx, parsed)
	return err
}

func (c *Client) chatNameForEvent(chatJID, senderJID, pushName string, fromMe, isGroup bool) string {
	if name := c.ResolveName(chatJID); name != "" {
		return name
	}
	if !isGroup && !fromMe {
		if name := strings.TrimSpace(pushName); name != "" {
			return name
		}
		if name := c.ResolveName(senderJID); name != "" {
			return name
		}
	}
	return c.ResolveLabel(chatJID)
}
