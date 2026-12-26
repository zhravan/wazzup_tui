package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/zhravan/wazzup_tui/internal/domain"
)

func TestChatListShowsPreviewTimeAndUnread(t *testing.T) {
	at := time.Unix(1700000000, 0)
	m := model{
		width:  100,
		height: 30,
		chats: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice", LastMessage: "secret preview text", LastMessageAt: at, Unread: 3},
			{JID: "222@g.us", Name: "Family Group", LastMessage: "group preview text", LastMessageAt: at},
		},
		selected: 0,
		active:   "111@s.whatsapp.net",
		status:   "Connected",
		messages: []domain.Message{
			{Body: "hello from alice", SenderJID: "111@s.whatsapp.net", Timestamp: at},
		},
	}
	view := stripANSI(m.View())
	left := leftPane(view)
	if !strings.Contains(left, "Alice") {
		t.Fatalf("expected chat name Alice in view:\n%s", view)
	}
	if !strings.Contains(left, "Family Group") {
		t.Fatalf("expected chat name Family Group in view:\n%s", view)
	}
	if !strings.Contains(left, "secret preview text") || !strings.Contains(left, "group preview text") {
		t.Fatalf("chat list should show last-message previews:\n%s", view)
	}
	if stamp := formatChatTime(at); stamp == "" || !strings.Contains(left, stamp) {
		t.Fatalf("chat list should show last-message time %q:\n%s", stamp, view)
	}
	if !strings.Contains(view, "hello from alice") {
		t.Fatalf("expected selected chat window to show messages:\n%s", view)
	}
	if strings.Contains(view, "Tab switch pane") || strings.Contains(view, "Type a message and press Enter") {
		t.Fatalf("chrome should stay out of the way:\n%s", view)
	}
	if !strings.Contains(left, "3") {
		t.Fatalf("expected unread count on the chat row:\n%s", view)
	}
	if !strings.Contains(left, "Alice") || !strings.Contains(left, "Family Group") {
		t.Fatalf("expected both chat names in the list:\n%s", left)
	}
	alice := strings.Index(left, "Alice")
	family := strings.Index(left, "Family Group")
	if alice < 0 || family < 0 || family <= alice {
		t.Fatalf("expected Family Group after Alice in the chat list:\n%s", left)
	}
	between := left[alice:family]
	if strings.Count(between, "\n") < 3 {
		t.Fatalf("expected a blank spacer line between chat names:\n%s", left)
	}
}

func TestGroupChatShowsSenderAndKind(t *testing.T) {
	m := model{
		width:  100,
		height: 30,
		chats: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice"},
			{JID: "222@g.us", Name: "Family Group"},
		},
		selected: 1,
		active:   "222@g.us",
		status:   "Connected",
		messages: []domain.Message{
			{Body: "hello group", SenderJID: "111@s.whatsapp.net", Timestamp: time.Unix(1700000000, 0)},
		},
	}
	view := stripANSI(m.View())
	if !strings.Contains(view, "Family Group") {
		t.Fatalf("expected group chat window title:\n%s", view)
	}
	if strings.Contains(view, "Group chat") {
		t.Fatalf("group kind label should stay off the message pane:\n%s", view)
	}
	if !strings.Contains(view, "Alice") {
		t.Fatalf("expected group messages to show sender name:\n%s", view)
	}
	if !strings.Contains(view, "hello group") {
		t.Fatalf("expected group message body:\n%s", view)
	}
}

func TestOwnMessagesAlignRightAndSendersUseColors(t *testing.T) {
	m := model{
		width:  100,
		height: 24,
		chats: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice"},
			{JID: "222@g.us", Name: "Family Group"},
		},
		selected: 1,
		active:   "222@g.us",
		status:   "Connected",
		messages: []domain.Message{
			{Body: "hello from alice", SenderJID: "111@s.whatsapp.net", Timestamp: time.Unix(1700000000, 0)},
			{Body: "hello from bob", SenderJID: "333@s.whatsapp.net", Timestamp: time.Unix(1700000060, 0)},
			{Body: "hello from me", FromMe: true, Timestamp: time.Unix(1700000120, 0)},
		},
	}
	view := m.View()
	plain := stripANSI(view)
	var aliceLine, mineLine string
	for _, line := range strings.Split(plain, "\n") {
		if strings.Contains(line, "hello from alice") {
			aliceLine = line
		}
		if strings.Contains(line, "hello from me") {
			mineLine = line
		}
	}
	if aliceLine == "" || mineLine == "" {
		t.Fatalf("expected both sides of the conversation:\n%s", plain)
	}
	aliceAt := strings.Index(aliceLine, "hello from alice")
	mineAt := strings.Index(mineLine, "hello from me")
	if aliceAt < 0 || mineAt < 0 || mineAt <= aliceAt {
		t.Fatalf("expected own messages on the right and incoming messages on the left:\n%s", plain)
	}
	if colorForSender("111@s.whatsapp.net") == colorForSender("333@s.whatsapp.net") {
		t.Fatal("expected different participants to get different colors")
	}
	if !strings.Contains(view, "hello from alice") || !strings.Contains(view, "hello from me") {
		t.Fatalf("expected colored sender messages to render:\n%s", plain)
	}
	aliceIdx, bobIdx := -1, -1
	plainLines := strings.Split(plain, "\n")
	for i, line := range plainLines {
		if strings.Contains(line, "hello from alice") {
			aliceIdx = i
		}
		if strings.Contains(line, "hello from bob") {
			bobIdx = i
		}
	}
	if aliceIdx < 0 || bobIdx != aliceIdx+2 || strings.TrimSpace(strings.Split(plainLines[aliceIdx+1], "│")[len(strings.Split(plainLines[aliceIdx+1], "│"))-1]) != "" {
		t.Fatalf("expected a blank line between messages:\n%s", plain)
	}
}

func TestReactCommandOpensEmojiPicker(t *testing.T) {
	m := model{
		width:  100,
		height: 24,
		chats:  []domain.Chat{{JID: "111@s.whatsapp.net", Name: "Alice"}},
		active: "111@s.whatsapp.net",
		input:  "/react",
		focus:  focusComposer,
		messages: []domain.Message{
			{ID: "m1", Body: "hello", Timestamp: time.Unix(1700000000, 0)},
		},
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	got := next.(model)
	if !got.reacting {
		t.Fatal("expected /react to open the emoji picker")
	}
	view := stripANSI(got.View())
	if !strings.Contains(view, "react") || !strings.Contains(view, "👍") {
		t.Fatalf("expected emoji choices in the chat window:\n%s", view)
	}
	if !strings.Contains(view, "Alice") {
		t.Fatalf("chat list should stay visible during react:\n%s", view)
	}
	next, _ = got.Update(tea.KeyMsg{Type: tea.KeyRight})
	picked := next.(model)
	if picked.reactIndex != 1 {
		t.Fatalf("expected right arrow to move the emoji selection, got %d", picked.reactIndex)
	}
	next, _ = picked.Update(tea.KeyMsg{Type: tea.KeyEnter})
	sent := next.(model)
	if sent.reacting {
		t.Fatal("expected enter to close the emoji picker")
	}
}

func TestTypingWritesWithoutModeSwitch(t *testing.T) {
	m := model{
		width:  100,
		height: 30,
		chats: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice"},
		},
		active: "111@s.whatsapp.net",
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("h")})
	got := next.(model)
	if got.input != "h" {
		t.Fatalf("expected typing to write a message immediately, got %q", got.input)
	}
	next, _ = got.Update(tea.KeyMsg{Type: tea.KeySpace})
	got = next.(model)
	next, _ = got.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("i")})
	got = next.(model)
	if got.input != "h i" {
		t.Fatalf("expected space to be typed into the message, got %q", got.input)
	}
}

func TestChatReloadKeepsOpenConversation(t *testing.T) {
	m := model{
		chats: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice"},
			{JID: "222@g.us", Name: "Family Group"},
		},
		selected: 0,
		active:   "111@s.whatsapp.net",
	}
	next, _ := m.Update(chatsMsg{
		{JID: "222@g.us", Name: "Family Group"},
		{JID: "111@s.whatsapp.net", Name: "Alice"},
	})
	got := next.(model)
	if got.active != "111@s.whatsapp.net" || got.selected != 1 {
		t.Fatalf("expected the open chat to stay selected after reload, selected=%d active=%q", got.selected, got.active)
	}
}

func TestSearchHitScrollsToMatchingMessage(t *testing.T) {
	messages := []domain.Message{
		{ID: "m1", ChatJID: "111@s.whatsapp.net", Body: "first hit", Timestamp: time.Unix(1700000000, 0)},
	}
	for i := 0; i < 20; i++ {
		messages = append(messages, domain.Message{
			ID:        fmt.Sprintf("later-%d", i),
			ChatJID:   "111@s.whatsapp.net",
			Body:      fmt.Sprintf("later message %d", i),
			Timestamp: time.Unix(1700000060+int64(i), 0),
		})
	}
	m := model{
		width:  100,
		height: 24,
		chats:  []domain.Chat{{JID: "111@s.whatsapp.net", Name: "Alice"}},
		active: "111@s.whatsapp.net",
		results: []domain.Message{
			{ID: "m1", ChatJID: "111@s.whatsapp.net", Body: "first hit"},
			{ID: "later-0", ChatJID: "111@s.whatsapp.net", Body: "later message 0"},
		},
		selected: 0,
		messages: messages,
	}
	next, _ := m.openSelected()
	got := next.(model)
	if got.focusMessageID != "m1" {
		t.Fatalf("expected the first search hit to be focused, got %q", got.focusMessageID)
	}
	if got.messageScroll == 0 {
		t.Fatal("expected opening an older search hit to scroll away from the latest messages")
	}
	view := stripANSI(got.View())
	if !strings.Contains(view, "first hit") {
		t.Fatalf("expected the matching message to be visible:\n%s", view)
	}
}

func TestChatListDoesNotRepeatTheSameChat(t *testing.T) {
	m := model{
		width:  80,
		height: 20,
		status: "Connected",
		focus:  focusChats,
		chats: []domain.Chat{
			{JID: "1@g.us", Name: "Aitools.29"},
			{JID: "1@g.us", Name: "Aitools.29"},
			{JID: "2@g.us", Name: "MICROSOFT OA  -1"},
			{JID: "3@g.us", Name: "Firmware Discussions"},
			{JID: "4@g.us", Name: "🎀Liya🎀"},
		},
		selected: 0,
		active:   "1@g.us",
	}
	next, _ := m.Update(chatsMsg(m.chats))
	got := next.(model)
	if len(got.chats) != 4 {
		t.Fatalf("expected duplicate JIDs to collapse to 4 chats, got %d", len(got.chats))
	}
	plain := stripANSI(got.View())
	left := leftPane(plain)
	if strings.Count(left, "Aitools.29") != 1 {
		t.Fatalf("chat list repeated Aitools.29:\n%s", plain)
	}
	if strings.Count(left, "MICROSOFT OA") != 1 {
		t.Fatalf("chat list repeated MICROSOFT OA:\n%s", plain)
	}
	if strings.Count(left, "Firmware Discussions") != 1 {
		t.Fatalf("chat list repeated Firmware Discussions:\n%s", plain)
	}
}

func TestChatClickSelectsTheClickedRow(t *testing.T) {
	m := model{width: 100, height: 30}
	if got := m.chatIndexAt(2); got != 0 {
		t.Fatalf("expected the first chat row to be index 0, got %d", got)
	}
	if got := m.chatIndexAt(3); got != 0 {
		t.Fatalf("expected the preview line of the first chat to stay index 0, got %d", got)
	}
	if got := m.chatIndexAt(4); got != 0 {
		t.Fatalf("expected the spacer line of the first chat to stay index 0, got %d", got)
	}
	if got := m.chatIndexAt(5); got != 1 {
		t.Fatalf("expected the second chat row to be index 1, got %d", got)
	}
}

func TestArrowKeysChangeChat(t *testing.T) {
	m := model{
		width:  100,
		height: 30,
		chats: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice"},
			{JID: "222@g.us", Name: "Family Group"},
		},
		selected: 0,
		active:   "111@s.whatsapp.net",
		focus:    focusChats,
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	got := next.(model)
	if got.selected != 1 || got.active != "222@g.us" {
		t.Fatalf("expected down arrow to open the next chat, selected=%d active=%q", got.selected, got.active)
	}
}

func TestArrowKeysScrollMessagesWhenChatPaneFocused(t *testing.T) {
	msgs := make([]domain.Message, 0, 30)
	for i := 0; i < 30; i++ {
		msgs = append(msgs, domain.Message{
			ID:        fmt.Sprintf("m%d", i),
			Body:      fmt.Sprintf("message %d with enough text to take a line", i),
			FromMe:    i%2 == 0,
			Timestamp: time.Unix(1700000000+int64(i), 0),
		})
	}
	m := model{
		width:    100,
		height:   24,
		chats:    []domain.Chat{{JID: "111@s.whatsapp.net", Name: "Alice"}},
		selected: 0,
		active:   "111@s.whatsapp.net",
		focus:    focusChats,
		messages: msgs,
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRight})
	focused := next.(model)
	if focused.focus != focusMessages {
		t.Fatalf("expected right arrow to focus the message pane, got %v", focused.focus)
	}
	next, _ = focused.Update(tea.KeyMsg{Type: tea.KeyUp})
	scrolled := next.(model)
	if scrolled.selected != 0 || scrolled.active != "111@s.whatsapp.net" {
		t.Fatalf("selecting messages should not change the selected chat")
	}
	if scrolled.focusMessageID != msgs[len(msgs)-2].ID {
		t.Fatalf("expected up arrow to select the previous message, got %q", scrolled.focusMessageID)
	}
	view := stripANSI(scrolled.View())
	if !strings.Contains(view, "Alice") {
		t.Fatalf("both windows should stay visible while selecting messages:\n%s", view)
	}
}

func TestBothWindowsStayVisibleWithLongMessages(t *testing.T) {
	long := strings.Repeat("This is a long wrapped message that must stay inside the chat window. ", 12)
	m := model{
		width:  80,
		height: 24,
		chats: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice"},
			{JID: "222@g.us", Name: "Family Group"},
		},
		selected: 1,
		active:   "222@g.us",
		status:   "Connected",
		messages: []domain.Message{
			{Body: long, SenderJID: "111@s.whatsapp.net", Timestamp: time.Unix(1700000000, 0)},
			{Body: long, FromMe: true, Timestamp: time.Unix(1700000060, 0)},
		},
	}
	assertBothWindows(t, m, "Family Group")
}

func TestBothWindowsStayVisibleDuringHelpAndSearch(t *testing.T) {
	base := model{
		width:  90,
		height: 24,
		chats: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice"},
			{JID: "222@g.us", Name: "Family Group"},
		},
		selected: 0,
		active:   "111@s.whatsapp.net",
		status:   "Connected",
		messages: []domain.Message{
			{Body: "hello from alice", SenderJID: "111@s.whatsapp.net", Timestamp: time.Unix(1700000000, 0)},
		},
	}

	help := base
	help.showHelp = true
	assertBothWindows(t, help, "Alice")
	if !strings.Contains(stripANSI(help.View()), "keys") {
		t.Fatalf("expected help to appear in the chat window:\n%s", stripANSI(help.View()))
	}
	next, _ := help.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	stillOpen := next.(model)
	if !stillOpen.showHelp {
		t.Fatal("expected help to stay open after an unrelated key")
	}
	next, _ = stillOpen.Update(tea.KeyMsg{Type: tea.KeyDown})
	scrolled := next.(model)
	if !scrolled.showHelp {
		t.Fatal("expected down arrow to scroll help instead of closing it")
	}
	seen := stripANSI(help.View())
	for i := 0; i < 20 && !strings.Contains(seen, "/open"); i++ {
		next, _ = help.Update(tea.KeyMsg{Type: tea.KeyDown})
		help = next.(model)
		seen += "\n" + stripANSI(help.View())
	}
	if !strings.Contains(seen, "/open") || !strings.Contains(seen, "ctrl+c") {
		t.Fatalf("expected help scrolling to reveal the remaining shortcuts:\n%s", seen)
	}
	next, _ = help.Update(tea.KeyMsg{Type: tea.KeyEsc})
	closed := next.(model)
	if closed.showHelp {
		t.Fatal("expected esc to close help")
	}

	search := base
	search.searching = true
	search.query = "hello"
	assertBothWindows(t, search, "Alice")
	if !strings.Contains(stripANSI(search.View()), "search") {
		t.Fatalf("expected search to appear in the chat window:\n%s", stripANSI(search.View()))
	}
}

func assertBothWindows(t *testing.T, m model, openChat string) {
	t.Helper()
	view := stripANSI(m.View())
	lines := strings.Split(view, "\n")
	if len(lines) > m.height {
		t.Fatalf("view has %d lines, taller than terminal height %d:\n%s", len(lines), m.height, view)
	}
	if !strings.Contains(view, "Alice") || !strings.Contains(view, "Family Group") {
		t.Fatalf("chat names disappeared from the left window:\n%s", view)
	}
	if !strings.Contains(view, openChat) {
		t.Fatalf("open chat window disappeared:\n%s", view)
	}
	if !strings.Contains(view, "│") {
		t.Fatalf("two-column divider disappeared:\n%s", view)
	}
}

func TestViewLinesStayInsideTerminal(t *testing.T) {
	m := model{
		width:  80,
		height: 20,
		status: "Connected",
		focus:  focusChats,
		chats: []domain.Chat{
			{JID: "1@g.us", Name: "🎀Liya🎀"},
			{JID: "2@g.us", Name: "PEP: Food🥣🥑🧋🧆"},
			{JID: "3@g.us", Name: "🏡Maaliyam veedu family🙈"},
			{JID: "4@s.whatsapp.net", Name: "Ranjith LP"},
		},
		selected: 1,
		active:   "2@g.us",
		messages: []domain.Message{
			{Body: "How can this feature be edited to remove a 15 min gap?", SenderJID: "1@g.us", Timestamp: time.Unix(1700000000, 0)},
			{Body: "Okay, noted. We will be adding the option for 0 minutes.", FromMe: true, Timestamp: time.Unix(1700000600, 0)},
		},
	}
	view := m.View()
	lines := strings.Split(view, "\n")
	if len(lines) != m.height {
		t.Fatalf("expected exactly %d lines, got %d", m.height, len(lines))
	}
	for i, line := range lines {
		if w := ansi.StringWidth(line); w > m.width {
			t.Fatalf("line %d is %d columns wide, wider than %d: %q", i, w, m.width, stripANSI(line))
		}
	}
	plain := stripANSI(view)
	if strings.Count(plain, "PEP: Food") < 1 {
		t.Fatalf("open chat title disappeared:\n%s", plain)
	}
}

func TestNewChatListsContactsSeparately(t *testing.T) {
	m := model{
		width:        100,
		height:       30,
		composingNew: true,
		contacts: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice Contact"},
			{JID: "333@s.whatsapp.net", Name: "Bob Contact"},
		},
		chats: []domain.Chat{
			{JID: "222@g.us", Name: "Family Group"},
		},
		status: "Choose a contact to start a chat",
	}
	view := stripANSI(m.View())
	if !strings.Contains(view, "pick a contact") {
		t.Fatalf("expected new chat setup:\n%s", view)
	}
	if !strings.Contains(view, "Alice Contact") || !strings.Contains(view, "Bob Contact") {
		t.Fatalf("expected contacts in the new chat list:\n%s", view)
	}
	if strings.Contains(view, "Family Group") {
		t.Fatalf("new chat list should not show existing chats:\n%s", view)
	}
}

func TestMessagesShowReactionsAndDeliveryTicks(t *testing.T) {
	m := model{
		width:  100,
		height: 24,
		chats:  []domain.Chat{{JID: "111@s.whatsapp.net", Name: "Alice"}},
		active: "111@s.whatsapp.net",
		status: "Connected",
		messages: []domain.Message{
			{ID: "m1", Body: "on my way", FromMe: true, Status: "read", Reactions: "👍 2", Timestamp: time.Unix(1700000000, 0)},
			{ID: "m2", Body: "see you", SenderJID: "111@s.whatsapp.net", Status: "received", Reactions: "❤️", Timestamp: time.Unix(1700000060, 0)},
		},
	}
	view := stripANSI(m.View())
	if !strings.Contains(view, "✓✓") {
		t.Fatalf("expected delivery ticks on the outgoing message:\n%s", view)
	}
	if !strings.Contains(view, "👍 2") || !strings.Contains(view, "❤️") {
		t.Fatalf("expected reactions on the messages:\n%s", view)
	}
}

func TestConnectionEventsReportLogoutRevokeAndOffline(t *testing.T) {
	m := model{width: 100, height: 24, status: "Connected"}
	next, _ := m.Update(incomingMsg(domain.Event{Connection: "offline"}))
	got := next.(model)
	if got.status != "Offline, reconnecting" {
		t.Fatalf("expected offline reconnect status, got %q", got.status)
	}
	if !strings.Contains(strings.ToLower(stripANSI(got.View())), "offline") {
		t.Fatalf("expected the header to show offline:\n%s", stripANSI(got.View()))
	}
	next, _ = got.Update(incomingMsg(domain.Event{Connection: "logged out"}))
	got = next.(model)
	if got.status != "Logged out" {
		t.Fatalf("expected logged out status, got %q", got.status)
	}
	next, _ = got.Update(incomingMsg(domain.Event{Connection: "revoked"}))
	got = next.(model)
	if got.status != "Session revoked" {
		t.Fatalf("expected revoked status, got %q", got.status)
	}
	next, _ = got.Update(incomingMsg(domain.Event{Connection: "connected"}))
	got = next.(model)
	if got.status != "Connected" {
		t.Fatalf("expected connected status after recovery, got %q", got.status)
	}
}

func TestSelectingOldestMessageKeepsTheChatOpen(t *testing.T) {
	m := model{
		width:  100,
		height: 24,
		chats:  []domain.Chat{{JID: "111@s.whatsapp.net", Name: "Alice"}},
		active: "111@s.whatsapp.net",
		focus:  focusMessages,
		messages: []domain.Message{
			{ID: "old", Body: "oldest local message", Timestamp: time.Unix(1700000000, 0)},
			{ID: "new", Body: "latest local message", Timestamp: time.Unix(1700000060, 0)},
		},
		focusMessageID: "old",
		messageLimit:   300,
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyUp})
	got := next.(model)
	if got.active != "111@s.whatsapp.net" || got.focusMessageID != "old" {
		t.Fatalf("expected to stay on the oldest loaded message, active=%q focus=%q", got.active, got.focusMessageID)
	}
	if cmd != nil {
		t.Fatal("without a live store, reaching the oldest message should not start a history request")
	}
	view := stripANSI(got.View())
	if !strings.Contains(view, "oldest local message") {
		t.Fatalf("expected the oldest loaded message to stay visible:\n%s", view)
	}
}

func TestSelectedMessageTargetsAttachmentAndReply(t *testing.T) {
	m := model{
		width:  100,
		height: 30,
		chats:  []domain.Chat{{JID: "111@s.whatsapp.net", Name: "Alice"}},
		active: "111@s.whatsapp.net",
		focus:  focusMessages,
		messages: []domain.Message{
			{ID: "old-image", Body: "[image] older photo", Timestamp: time.Unix(1700000000, 0)},
			{ID: "latest-text", Body: "just text", Timestamp: time.Unix(1700000060, 0)},
		},
		focusMessageID: "old-image",
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	got := next.(model)
	if !got.previewing {
		t.Fatal("expected p to preview the selected attachment")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	got = next.(model)
	if got.replyToID != "old-image" {
		t.Fatalf("expected reply to target the selected message, got %q", got.replyToID)
	}
	if got.focus != focusComposer {
		t.Fatalf("expected reply to focus the composer, got %v", got.focus)
	}
	view := stripANSI(got.View())
	if !strings.Contains(view, "older photo") {
		t.Fatalf("expected the reply target to stay visible:\n%s", view)
	}

	m.focusMessageID = "latest-text"
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	got = next.(model)
	if got.previewing {
		t.Fatal("preview should not jump from the selected text message to a later attachment")
	}
	if got.status != "Selected message has no attachment" {
		t.Fatalf("expected a selected-message attachment error, got %q", got.status)
	}
}

func TestAttachmentPreviewStaysInChatWindow(t *testing.T) {
	m := model{
		width:  100,
		height: 30,
		chats:  []domain.Chat{{JID: "111@s.whatsapp.net", Name: "Alice"}},
		active: "111@s.whatsapp.net",
		focus:  focusMessages,
		messages: []domain.Message{
			{ID: "m1", Body: "[image] attachment", Timestamp: time.Unix(1700000000, 0)},
		},
		focusMessageID: "m1",
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("p")})
	got := next.(model)
	if !got.previewing {
		t.Fatal("expected p to open the attachment preview")
	}
	view := stripANSI(got.View())
	if !strings.Contains(view, "preview") {
		t.Fatalf("expected preview in the chat window:\n%s", view)
	}
	if !strings.Contains(view, "Alice") {
		t.Fatalf("both windows should stay visible during preview:\n%s", view)
	}
}

func TestSelectingChatOpensWindow(t *testing.T) {
	m := model{
		chats: []domain.Chat{
			{JID: "111@s.whatsapp.net", Name: "Alice"},
			{JID: "222@g.us", Name: "Family Group"},
		},
		selected: 1,
	}
	next, cmd := m.openSelected()
	opened := next.(model)
	if opened.active != "222@g.us" {
		t.Fatalf("expected selected group chat to open, got %q", opened.active)
	}
	if cmd != nil {
		t.Fatal("expected no load command when app is unset")
	}
}

func leftPane(view string) string {
	var b strings.Builder
	for _, line := range strings.Split(view, "\n") {
		if i := strings.Index(line, "│"); i >= 0 {
			b.WriteString(line[:i])
		} else {
			b.WriteString(line)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func stripANSI(s string) string {
	var b strings.Builder
	inEscape := false
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			inEscape = true
			continue
		}
		if inEscape {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEscape = false
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
