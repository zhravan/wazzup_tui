package whatsapp

import (
	"context"
	"sort"
	"strings"

	"github.com/zhravan/wazzup_tui/internal/domain"
	"go.mau.fi/whatsmeow/types"
)

func (c *Client) ListContacts(ctx context.Context) ([]domain.Chat, error) {
	if c == nil || c.client == nil || c.client.Store == nil || c.client.Store.Contacts == nil {
		return nil, nil
	}
	raw, err := c.client.Store.Contacts.GetAllContacts(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]domain.Chat{}
	for jid, info := range raw {
		chatJID, name := c.contactChat(ctx, jid, info)
		if chatJID == "" {
			continue
		}
		if existing, ok := seen[chatJID]; ok && strings.TrimSpace(existing.Name) != "" && name == "" {
			continue
		}
		if name == "" {
			name = c.ResolveLabel(chatJID)
		}
		if name == "" {
			continue
		}
		seen[chatJID] = domain.Chat{JID: chatJID, Name: name}
	}
	if groups, groupErr := c.client.GetJoinedGroups(ctx); groupErr == nil {
		for _, group := range groups {
			if group == nil || group.JID.IsEmpty() {
				continue
			}
			name := strings.TrimSpace(group.Name)
			if name == "" {
				name = "Group " + group.JID.User
			}
			seen[group.JID.String()] = domain.Chat{JID: group.JID.String(), Name: name}
		}
	}
	out := make([]domain.Chat, 0, len(seen))
	for _, chat := range seen {
		out = append(out, chat)
	}
	sort.Slice(out, func(i, j int) bool {
		left, right := strings.ToLower(out[i].Name), strings.ToLower(out[j].Name)
		if left == right {
			return out[i].JID < out[j].JID
		}
		return left < right
	})
	return out, nil
}

func (c *Client) contactChat(ctx context.Context, jid types.JID, info types.ContactInfo) (string, string) {
	if jid.IsEmpty() || jid.Server == types.BroadcastServer || jid.Server == "newsletter" {
		return "", ""
	}
	name := bestContactName(info)
	if jid.Server == types.HiddenUserServer {
		if pn := c.phoneJID(ctx, jid); !pn.IsEmpty() {
			if pnName := c.contactName(ctx, pn); pnName != "" {
				name = pnName
			}
			return pn.String(), name
		}
	}
	if jid.Server == types.DefaultUserServer || jid.Server == types.GroupServer || jid.Server == types.HiddenUserServer {
		return jid.String(), name
	}
	return "", ""
}
