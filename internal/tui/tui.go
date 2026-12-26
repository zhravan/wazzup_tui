package tui

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/zhravan/wazzup_tui/internal/app"
	"github.com/zhravan/wazzup_tui/internal/domain"
)

type paneFocus int

const (
	focusChats paneFocus = iota
	focusMessages
	focusComposer
)

type model struct {
	ctx              context.Context
	app              *app.Application
	chats            []domain.Chat
	contacts         []domain.Chat
	messages         []domain.Message
	results          []domain.Message
	selected         int
	active           string
	input            string
	filter           string
	query            string
	filtering        bool
	searching        bool
	composingNew     bool
	showArchived     bool
	showStarred      bool
	messageScroll    int
	messageLimit     int
	historyLoading   bool
	historyExhausted bool
	focusMessageID   string
	replyToID        string
	showHelp         bool
	helpScroll       int
	previewing       bool
	preview          domain.Attachment
	reacting         bool
	reactIndex       int
	focus            paneFocus
	width, height    int
	status           string
	err              error
}

type chatsMsg []domain.Chat
type contactsMsg []domain.Chat
type messagesMsg struct {
	jid      string
	messages []domain.Message
}
type searchMsg []domain.Message
type incomingMsg domain.Event
type errMsg error
type statusMsg string
type olderMessagesMsg struct {
	jid      string
	messages []domain.Message
	limit    int
}
type historyRequestedMsg struct {
	jid   string
	limit int
	count int
}
type historyWaitMsg struct {
	jid   string
	limit int
	count int
}

var (
	accent   = lipgloss.Color("#25D366")
	muted    = lipgloss.Color("#8696A0")
	line     = lipgloss.Color("#2A3942")
	ink      = lipgloss.Color("#E9EDEF")
	dim      = lipgloss.Color("#AEBAC1")
	selectBg = lipgloss.Color("#2A3942")
	danger   = lipgloss.Color("#F15C6D")
)

func Run(ctx context.Context, a *app.Application, archived bool) error {
	if err := a.Start(ctx); err != nil {
		return fmt.Errorf("WhatsApp connection: %w", err)
	}
	m := model{
		ctx:          ctx,
		app:          a,
		status:       "Connected",
		showArchived: archived,
		width:        100,
		height:       30,
	}
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case evt, ok := <-a.WA.Events():
				if !ok {
					return
				}
				p.Send(incomingMsg(evt))
			}
		}
	}()
	_, err := p.Run()
	return err
}

func (m model) Init() tea.Cmd { return loadChats(m.app, m.showArchived) }

func loadChats(a *app.Application, archived bool) tea.Cmd {
	return func() tea.Msg {
		v, e := a.Chats(archived)
		if e != nil {
			return errMsg(e)
		}
		return chatsMsg(v)
	}
}

func loadMessages(a *app.Application, jid string, limit int) tea.Cmd {
	return func() tea.Msg {
		v, e := a.MessagesLimit(jid, limit)
		if e != nil {
			return errMsg(e)
		}
		return messagesMsg{jid: jid, messages: v}
	}
}

func (m model) messageLimitOrDefault() int {
	if m.messageLimit > 0 {
		return m.messageLimit
	}
	return 300
}

func loadOlderHistory(ctx context.Context, a *app.Application, jid string, limit int, oldest domain.Message) tea.Cmd {
	return func() tea.Msg {
		count, err := a.MessageCount(jid)
		if err != nil {
			return errMsg(err)
		}
		if count > limit {
			next := limit + 300
			msgs, loadErr := a.MessagesLimit(jid, next)
			if loadErr != nil {
				return errMsg(loadErr)
			}
			return olderMessagesMsg{jid: jid, messages: msgs, limit: next}
		}
		if err = a.LoadOlder(ctx, jid, oldest, 50); err != nil {
			return errMsg(err)
		}
		return historyRequestedMsg{jid: jid, limit: limit, count: count}
	}
}

func waitForHistory(jid string, limit, count int) tea.Cmd {
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg {
		return historyWaitMsg{jid: jid, limit: limit, count: count}
	})
}

func searchMessages(a *app.Application, q string) tea.Cmd {
	return func() tea.Msg {
		v, e := a.Search(q)
		if e != nil {
			return errMsg(e)
		}
		return searchMsg(v)
	}
}

func loadContacts(ctx context.Context, a *app.Application) tea.Cmd {
	return func() tea.Msg {
		if a == nil {
			return contactsMsg(nil)
		}
		v, e := a.Contacts(ctx)
		if e != nil {
			return errMsg(e)
		}
		return contactsMsg(v)
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case tea.KeyMsg:
		return m.handleKey(v)
	case tea.MouseMsg:
		return m.handleMouse(v)
	case contactsMsg:
		m.contacts = []domain.Chat(v)
		m.selected = 0
		if len(m.visibleContacts()) == 0 {
			m.status = "No contacts match"
		} else {
			m.status = "Choose a contact to start a chat"
		}
	case chatsMsg:
		if m.composingNew {
			return m, nil
		}
		m.chats = dedupeChats([]domain.Chat(v))
		if m.showStarred {
			filtered := make([]domain.Chat, 0, len(m.chats))
			for _, chat := range m.chats {
				if chat.Pinned {
					filtered = append(filtered, chat)
				}
			}
			m.chats = filtered
		}
		keep := m.active
		if keep == "" {
			keep = m.selectedJID()
		}
		m = m.selectJID(keep)
		if m.selected >= m.listLen() {
			m.selected = max(0, m.listLen()-1)
		}
		if len(m.results) == 0 {
			return m.openSelected()
		}
	case messagesMsg:
		if v.jid == m.active {
			prevLatest := ""
			if len(m.messages) > 0 {
				prevLatest = m.messages[len(m.messages)-1].ID
			}
			following := m.focusMessageID == "" || m.focusMessageID == prevLatest
			m.messages = v.messages
			if following {
				m.messageScroll = 0
				if m.focus == focusMessages && len(m.messages) > 0 {
					m.focusMessageID = m.messages[len(m.messages)-1].ID
				}
			} else if m.focusMessageID != "" {
				m = m.scrollToMessage(m.focusMessageID)
			}
		}
	case searchMsg:
		m.results = []domain.Message(v)
		m.selected = 0
		if len(m.results) == 0 {
			m.status = "No matching messages"
			return m, nil
		}
		m.status = fmt.Sprintf("%d search results", len(m.results))
		return m.openSelected()
	case incomingMsg:
		e := domain.Event(v)
		if e.Connection != "" {
			m.status = connectionLabel(e.Connection)
			if e.Connection == "connected" {
				m.err = nil
			}
			return m, nil
		}
		if e.Chat != nil {
			if err := m.app.SaveChat(*e.Chat); err != nil {
				m.err = err
			}
			return m, loadChats(m.app, m.showArchived)
		}
		if e.Message != nil {
			if err := m.app.SaveIncoming(*e.Message); err != nil {
				m.err = err
			}
			if m.active == e.Message.ChatJID {
				return m, tea.Batch(loadMessages(m.app, m.active, m.messageLimitOrDefault()), m.markReadCmd(m.active))
			}
			return m, loadChats(m.app, m.showArchived)
		}
		if e.Reaction != nil {
			if err := m.app.SaveReaction(*e.Reaction); err != nil {
				m.err = err
			}
			if m.active == e.Reaction.ChatJID {
				return m, loadMessages(m.app, m.active, m.messageLimitOrDefault())
			}
			return m, nil
		}
		if len(e.ReceiptIDs) > 0 {
			for _, id := range e.ReceiptIDs {
				if err := m.app.SaveReceipt(e.ReceiptChat, id, e.ReceiptStatus); err != nil {
					m.err = err
				}
			}
			if m.active == e.ReceiptChat {
				return m, loadMessages(m.app, m.active, m.messageLimitOrDefault())
			}
		}
	case olderMessagesMsg:
		if v.jid == m.active {
			m.historyLoading = false
			m.messageLimit = v.limit
			if len(m.messages) > 0 {
				m.focusMessageID = m.messages[0].ID
			}
			m.messages = v.messages
			if m.focusMessageID != "" {
				m = m.scrollToMessage(m.focusMessageID)
			}
			m.status = "Loaded older messages"
		}
	case historyRequestedMsg:
		if v.jid == m.active {
			m.historyLoading = true
			m.messageLimit = v.limit + 50
			m.status = "Loading older messages"
			return m, waitForHistory(v.jid, m.messageLimit, v.count)
		}
	case historyWaitMsg:
		if v.jid != m.active || m.app == nil {
			return m, nil
		}
		count, err := m.app.MessageCount(v.jid)
		if err != nil {
			m.err = err
			m.historyLoading = false
			return m, nil
		}
		if count <= v.count {
			m.historyLoading = false
			m.historyExhausted = true
			m.status = "No older messages"
			return m, nil
		}
		limit := v.limit + (count - v.count)
		m.messageLimit = limit
		m.historyLoading = false
		if len(m.messages) > 0 {
			m.focusMessageID = m.messages[0].ID
		}
		m.status = "Loaded older messages"
		return m, loadMessages(m.app, v.jid, limit)
	case statusMsg:
		m.status = string(v)
		m.err = nil
	case errMsg:
		m.err = error(v)
		m.historyLoading = false
		m.status = "Something went wrong"
	}
	return m, nil
}

func (m model) handleKey(v tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := v.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if m.showHelp {
		return m.handleHelpKey(v)
	}
	if key == "f1" {
		m.showHelp = true
		m.helpScroll = 0
		return m, nil
	}
	if m.previewing {
		if key == "esc" || key == "p" || key == "enter" {
			m.previewing = false
			return m, nil
		}
		if key == "d" || key == "o" {
			m.previewing = false
			return m.attachmentAction(key)
		}
		return m, nil
	}
	if m.reacting {
		return m.handleReactKey(v)
	}
	if m.searching {
		return m.handleSearchKey(v)
	}
	if m.composingNew {
		return m.handleNewChatKey(v)
	}
	if m.filtering {
		return m.handleFilterKey(v)
	}

	switch key {
	case "tab":
		m.focus = (m.focus + 1) % 3
		return m, nil
	case "shift+tab":
		m.focus = (m.focus + 2) % 3
		return m, nil
	case "left":
		m.focus = focusChats
		return m, nil
	case "right":
		if m.active != "" {
			m.focus = focusMessages
			m = m.ensureMessageSelected()
		}
		return m, nil
	case "up":
		if m.focus == focusMessages || m.focus == focusComposer {
			m.focus = focusMessages
			return m.moveMessageSelection(-1)
		}
		return m.moveSelection(-1)
	case "down":
		if m.focus == focusMessages {
			return m.moveMessageSelection(1)
		}
		if m.focus == focusComposer {
			m.focus = focusMessages
			return m, nil
		}
		return m.moveSelection(1)
	case "pgup":
		m.focus = focusMessages
		return m.scrollMessages(m.messagePage())
	case "pgdown":
		m.focus = focusMessages
		return m.scrollMessages(-m.messagePage())
	case "home":
		if m.focus == focusMessages {
			m.messageScroll = m.maxMessageScroll()
			return m.maybeLoadOlder()
		}
		m.selected = 0
		if m.composingNew {
			return m, nil
		}
		return m.openSelected()
	case "end":
		if m.focus == focusMessages {
			m.messageScroll = 0
			return m, nil
		}
		if m.listLen() > 0 {
			m.selected = m.listLen() - 1
			if m.composingNew {
				return m, nil
			}
			return m.openSelected()
		}
		return m, nil
	case "/":
		if m.focus != focusComposer {
			m.filtering = true
			m.filter = ""
			m.results = nil
			m.selected = 0
			m.focus = focusChats
			return m.openSelected()
		}
		m.focus = focusComposer
		m.input += "/"
		return m, nil
	case "?":
		if m.focus != focusComposer {
			m.showHelp = true
			m.helpScroll = 0
			return m, nil
		}
		m.focus = focusComposer
		m.input += "?"
		return m, nil
	case "ctrl+n":
		return m.startNewChat()
	case "ctrl+f":
		m.filtering = true
		m.filter = ""
		m.results = nil
		m.selected = 0
		m.focus = focusChats
		return m.openSelected()
	case "f4":
		m.searching = true
		m.query = ""
		m.results = nil
		return m, nil
	case "ctrl+p":
		return m.togglePin()
	case "ctrl+a":
		return m.archiveSelected()
	case "f2":
		m.showArchived = !m.showArchived
		m.showStarred = false
		m.selected = 0
		m.results = nil
		m.filter = ""
		return m, loadChats(m.app, m.showArchived)
	case "f3":
		m.showStarred = !m.showStarred
		m.showArchived = false
		m.selected = 0
		m.results = nil
		m.filter = ""
		return m, loadChats(m.app, false)
	case "e":
		if m.focus == focusMessages {
			return m.startReply()
		}
		if text := typedText(v); text != "" && m.active != "" {
			m.focus = focusComposer
			m.input += text
		}
		return m, nil
	case "r":
		if m.focus == focusMessages {
			return m.startReact()
		}
		if text := typedText(v); text != "" && m.active != "" {
			m.focus = focusComposer
			m.input += text
		}
		return m, nil
	case "p", "d", "o":
		if m.focus == focusMessages {
			return m.attachmentAction(key)
		}
		if text := typedText(v); text != "" && m.active != "" {
			m.focus = focusComposer
			m.input += text
		}
		return m, nil
	case "esc":
		if m.previewing {
			m.previewing = false
			return m, nil
		}
		if len(m.results) > 0 {
			m.results = nil
			m.focusMessageID = ""
			m.selected = 0
			m.status = "Connected"
			m.focus = focusChats
			return m.openSelected()
		}
		if m.input != "" {
			m.input = ""
			return m, nil
		}
		if m.replyToID != "" {
			m.replyToID = ""
			m.status = "Connected"
			return m, nil
		}
		m.focus = focusChats
		return m, nil
	case "backspace":
		m.focus = focusComposer
		if len(m.input) > 0 {
			_, n := utf8.DecodeLastRuneInString(m.input)
			m.input = m.input[:len(m.input)-n]
		}
		return m, nil
	case "enter":
		if m.focus == focusChats && m.active != "" {
			m.focus = focusComposer
			return m, nil
		}
		if m.focus == focusMessages && strings.TrimSpace(m.input) == "" {
			return m.startReply()
		}
		if m.active != "" && strings.TrimSpace(m.input) != "" {
			body, jid := strings.TrimSpace(m.input), m.active
			if body == "/react" {
				m.input = ""
				return m.startReact()
			}
			reply, _ := m.replyTarget()
			m.input = ""
			m.replyToID = ""
			m.focus = focusComposer
			m.messageScroll = 0
			return m, m.sendCmd(jid, body, reply)
		}
		m.focus = focusComposer
		return m, nil
	default:
		if text := typedText(v); text != "" && m.active != "" {
			m.focus = focusComposer
			m.input += text
			if strings.TrimSpace(m.input) == "/react" && strings.HasSuffix(m.input, " ") {
				m.input = ""
				return m.startReact()
			}
		}
		return m, nil
	}
}

func typedText(v tea.KeyMsg) string {
	if v.Type == tea.KeySpace || v.String() == " " || v.String() == "space" {
		return " "
	}
	if v.Type == tea.KeyRunes {
		return string(v.Runes)
	}
	if len(v.Runes) > 0 {
		return string(v.Runes)
	}
	return ""
}

func (m model) startNewChat() (tea.Model, tea.Cmd) {
	m.composingNew = true
	m.filtering = false
	m.searching = false
	m.previewing = false
	m.filter = ""
	m.results = nil
	m.selected = 0
	m.focus = focusChats
	m.status = "Loading contacts"
	return m, loadContacts(m.ctx, m.app)
}

func (m model) handleNewChatKey(v tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch v.String() {
	case "esc":
		m.composingNew = false
		m.filter = ""
		m.selected = 0
		m.status = "Connected"
		if m.app != nil {
			return m, loadChats(m.app, m.showArchived)
		}
		return m.openSelected()
	case "enter":
		return m.openSelected()
	case "up":
		return m.moveSelection(-1)
	case "down":
		return m.moveSelection(1)
	case "backspace":
		if len(m.filter) > 0 {
			_, n := utf8.DecodeLastRuneInString(m.filter)
			m.filter = m.filter[:len(m.filter)-n]
			m.selected = 0
		}
	default:
		if text := typedText(v); text != "" {
			m.filter += text
			m.selected = 0
		}
	}
	return m, nil
}

func (m model) handleFilterKey(v tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch v.String() {
	case "esc":
		m.filtering = false
		m.filter = ""
		m.selected = 0
		return m.openSelected()
	case "enter":
		m.filtering = false
		return m, nil
	case "up":
		return m.moveSelection(-1)
	case "down":
		return m.moveSelection(1)
	case "backspace":
		if len(m.filter) > 0 {
			_, n := utf8.DecodeLastRuneInString(m.filter)
			m.filter = m.filter[:len(m.filter)-n]
			m.selected = 0
			return m.openSelected()
		}
	default:
		if text := typedText(v); text != "" {
			m.filter += text
			m.selected = 0
			return m.openSelected()
		}
	}
	return m, nil
}

func reactionChoices() []string {
	return []string{"👍", "❤️", "😂", "😮", "😢", "🙏", "🔥", "👏", "✅", "🎉"}
}

func (m model) startReact() (tea.Model, tea.Cmd) {
	if m.active == "" {
		return m, nil
	}
	m.reacting = true
	m.reactIndex = 0
	m.previewing = false
	m.focus = focusMessages
	m.status = "Pick a reaction"
	return m, nil
}

func (m model) handleReactKey(v tea.KeyMsg) (tea.Model, tea.Cmd) {
	choices := reactionChoices()
	switch v.String() {
	case "esc":
		m.reacting = false
		m.status = "Connected"
		return m, nil
	case "left", "up":
		m.reactIndex = (m.reactIndex + len(choices) - 1) % len(choices)
		return m, nil
	case "right", "down", "tab":
		m.reactIndex = (m.reactIndex + 1) % len(choices)
		return m, nil
	case "enter":
		return m.sendReaction(choices[clamp(m.reactIndex, len(choices))])
	default:
		if text := typedText(v); text != "" {
			for _, emoji := range choices {
				if text == emoji {
					return m.sendReaction(emoji)
				}
			}
			if len(text) == 1 && text[0] >= '1' && text[0] <= '9' {
				idx := int(text[0] - '1')
				if idx < len(choices) {
					return m.sendReaction(choices[idx])
				}
			}
			if text == "0" && len(choices) >= 10 {
				return m.sendReaction(choices[9])
			}
		}
	}
	return m, nil
}

func (m model) sendReaction(emoji string) (tea.Model, tea.Cmd) {
	m.reacting = false
	jid := m.active
	if jid == "" {
		return m, nil
	}
	if m.app == nil {
		m.status = "Reacted " + emoji
		return m, nil
	}
	return m, func() tea.Msg {
		msgs, err := m.app.MessagesLimit(jid, m.messageLimitOrDefault())
		if err != nil {
			return errMsg(err)
		}
		if len(msgs) == 0 {
			return errMsg(fmt.Errorf("no message to react to"))
		}
		target, ok := pickTargetMessage(msgs, m.focusMessageID)
		if !ok {
			return errMsg(fmt.Errorf("no message to react to"))
		}
		if err := m.app.React(m.ctx, jid, target, emoji); err != nil {
			return errMsg(err)
		}
		v, err := m.app.MessagesLimit(jid, m.messageLimitOrDefault())
		if err != nil {
			return errMsg(err)
		}
		return messagesMsg{jid: jid, messages: v}
	}
}

func (m model) handleSearchKey(v tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch v.String() {
	case "esc":
		m.searching = false
		m.query = ""
		m.results = nil
	case "enter":
		m.searching = false
		if strings.TrimSpace(m.query) != "" {
			return m, searchMessages(m.app, m.query)
		}
	case "backspace":
		if len(m.query) > 0 {
			_, n := utf8.DecodeLastRuneInString(m.query)
			m.query = m.query[:len(m.query)-n]
		}
	default:
		if text := typedText(v); text != "" {
			m.query += text
		}
	}
	return m, nil
}

func (m model) handleHelpKey(v tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch v.String() {
	case "esc", "?", "f1", "q":
		m.showHelp = false
		m.helpScroll = 0
		return m, nil
	case "up":
		return m.scrollHelp(-1), nil
	case "down":
		return m.scrollHelp(1), nil
	case "pgup":
		return m.scrollHelp(-m.helpPage()), nil
	case "pgdown":
		return m.scrollHelp(m.helpPage()), nil
	case "home":
		m.helpScroll = 0
		return m, nil
	case "end":
		m.helpScroll = m.maxHelpScroll()
		return m, nil
	}
	return m, nil
}

func (m model) helpPage() int {
	return max(3, m.bodyHeight()-2)
}

func (m model) maxHelpScroll() int {
	w, _ := m.termSize()
	rightW := max(8, w-m.leftWidth()-1)
	lines := len(m.helpLines(max(8, rightW-2)))
	visible := max(1, m.bodyHeight()-2)
	return max(0, lines-visible)
}

func (m model) scrollHelp(delta int) model {
	m.helpScroll += delta
	if m.helpScroll < 0 {
		m.helpScroll = 0
	}
	if maxScroll := m.maxHelpScroll(); m.helpScroll > maxScroll {
		m.helpScroll = maxScroll
	}
	return m
}

func (m model) handleMouse(v tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.showHelp {
		switch v.Button {
		case tea.MouseButtonWheelUp:
			return m.scrollHelp(-3), nil
		case tea.MouseButtonWheelDown:
			return m.scrollHelp(3), nil
		}
		return m, nil
	}
	leftW := m.leftWidth()
	switch v.Button {
	case tea.MouseButtonWheelUp:
		if v.X < leftW {
			m.focus = focusChats
			return m.moveSelection(-1)
		}
		m.focus = focusMessages
		return m.scrollMessages(3)
	case tea.MouseButtonWheelDown:
		if v.X < leftW {
			m.focus = focusChats
			return m.moveSelection(1)
		}
		m.focus = focusMessages
		return m.scrollMessages(-3)
	}
	if v.Action != tea.MouseActionPress || v.Button != tea.MouseButtonLeft {
		return m, nil
	}
	if m.reacting && v.X >= leftW {
		choices := reactionChoices()
		idx := (v.X - leftW - 1) / 4
		if idx >= 0 && idx < len(choices) {
			return m.sendReaction(choices[idx])
		}
		return m, nil
	}
	if v.X >= leftW {
		composerTop := 2 + m.bodyHeight() - 1
		if v.Y >= composerTop {
			m.focus = focusComposer
		} else {
			m.focus = focusMessages
		}
		return m, nil
	}
	m.focus = focusChats
	idx := m.chatIndexAt(v.Y)
	if idx < 0 || idx >= m.listLen() {
		return m, nil
	}
	m.selected = idx
	m.filtering = false
	return m.openSelected()
}

func (m model) scrollMessages(delta int) (tea.Model, tea.Cmd) {
	m.messageScroll += delta
	if m.messageScroll < 0 {
		m.messageScroll = 0
	}
	if maxScroll := m.maxMessageScroll(); m.messageScroll > maxScroll {
		m.messageScroll = maxScroll
	}
	if delta > 0 && m.messageScroll >= m.maxMessageScroll() {
		return m.maybeLoadOlder()
	}
	return m, nil
}

func (m model) messagePage() int {
	return max(4, m.bodyHeight()-4)
}

func (m model) ensureMessageSelected() model {
	if m.focusMessageID != "" {
		if _, ok := pickTargetMessage(m.messages, m.focusMessageID); ok {
			return m
		}
	}
	if len(m.messages) == 0 {
		m.focusMessageID = ""
		return m
	}
	m.focusMessageID = m.messages[len(m.messages)-1].ID
	return m
}

func (m model) selectedMessageIndex() int {
	if m.focusMessageID == "" {
		return len(m.messages) - 1
	}
	for i, msg := range m.messages {
		if msg.ID == m.focusMessageID {
			return i
		}
	}
	return len(m.messages) - 1
}

func (m model) moveMessageSelection(delta int) (tea.Model, tea.Cmd) {
	m = m.ensureMessageSelected()
	if len(m.messages) == 0 {
		return m, nil
	}
	idx := m.selectedMessageIndex() + delta
	if idx < 0 {
		m.focusMessageID = m.messages[0].ID
		m = m.scrollToMessage(m.focusMessageID)
		return m.maybeLoadOlder()
	}
	if idx >= len(m.messages) {
		idx = len(m.messages) - 1
	}
	m.focusMessageID = m.messages[idx].ID
	return m.scrollToMessage(m.focusMessageID), nil
}

func (m model) maybeLoadOlder() (tea.Model, tea.Cmd) {
	if m.app == nil || m.active == "" || m.historyLoading || m.historyExhausted || len(m.messages) == 0 {
		return m, nil
	}
	m.historyLoading = true
	m.status = "Loading older messages"
	oldest := m.messages[0]
	return m, loadOlderHistory(m.ctx, m.app, m.active, m.messageLimitOrDefault(), oldest)
}

func (m model) startReply() (tea.Model, tea.Cmd) {
	m = m.ensureMessageSelected()
	msg, ok := pickTargetMessage(m.messages, m.focusMessageID)
	if !ok {
		m.status = "No message to reply to"
		return m, nil
	}
	m.replyToID = msg.ID
	m.focusMessageID = msg.ID
	m.focus = focusComposer
	m.status = "Replying to " + cut(oneLine(msg.Body), 28)
	return m, nil
}

func (m model) replyTarget() (domain.Message, bool) {
	if m.replyToID == "" {
		return domain.Message{}, false
	}
	return pickTargetMessage(m.messages, m.replyToID)
}

func (m model) scrollToMessage(id string) model {
	target := -1
	for i, msg := range m.messages {
		if msg.ID == id {
			target = i
			break
		}
	}
	if target < 0 {
		return m
	}
	w, _ := m.termSize()
	width := max(8, w-m.leftWidth()-2)
	prefix := m
	prefix.messages = m.messages[:target+1]
	through := len(prefix.messageLines(width))
	total := len(m.messageLines(width))
	m.messageScroll = max(0, total-through)
	if maxScroll := m.maxMessageScroll(); m.messageScroll > maxScroll {
		m.messageScroll = maxScroll
	}
	return m
}

func (m model) maxMessageScroll() int {
	w, _ := m.termSize()
	rightW := max(8, w-m.leftWidth()-1)
	lines := len(m.messageLines(max(8, rightW-1)))
	visible := max(1, m.bodyHeight()-3)
	return max(0, lines-visible)
}

func (m model) moveSelection(delta int) (tea.Model, tea.Cmd) {
	next := m.selected + delta
	if next < 0 || next >= m.listLen() {
		return m, nil
	}
	m.selected = next
	if m.composingNew {
		return m, nil
	}
	return m.openSelected()
}

func (m model) togglePin() (tea.Model, tea.Cmd) {
	c, ok := m.selectedChat()
	if !ok || m.app == nil {
		return m, nil
	}
	if e := m.app.Pin(c.JID, !c.Pinned); e != nil {
		m.err = e
		return m, nil
	}
	if c.Pinned {
		m.status = "Chat unpinned"
	} else {
		m.status = "Chat pinned"
	}
	return m, loadChats(m.app, m.showArchived)
}

func (m model) archiveSelected() (tea.Model, tea.Cmd) {
	c, ok := m.selectedChat()
	if !ok || m.app == nil {
		return m, nil
	}
	if e := m.app.Archive(c.JID, true); e != nil {
		m.err = e
		return m, nil
	}
	m.status = "Chat archived"
	return m, loadChats(m.app, m.showArchived)
}

func (m model) sendCmd(jid, body string, reply domain.Message) tea.Cmd {
	targetID := m.focusMessageID
	limit := m.messageLimitOrDefault()
	return func() tea.Msg {
		var e error
		switch {
		case strings.HasPrefix(body, "/file "):
			e = m.app.SendFile(m.ctx, jid, strings.Trim(strings.TrimSpace(strings.TrimPrefix(body, "/file ")), "\""), "")
		case strings.HasPrefix(body, "/react "):
			msgs, loadErr := m.app.MessagesLimit(jid, limit)
			if loadErr != nil {
				return errMsg(loadErr)
			}
			target, ok := pickTargetMessage(msgs, targetID)
			if !ok {
				return errMsg(fmt.Errorf("no message to react to"))
			}
			e = m.app.React(m.ctx, jid, target, strings.TrimSpace(strings.TrimPrefix(body, "/react ")))
		case body == "/download" || body == "/open":
			msgs, loadErr := m.app.MessagesLimit(jid, limit)
			if loadErr != nil {
				return errMsg(loadErr)
			}
			msg, ok := targetAttachmentMessage(m.app, msgs, targetID)
			if !ok {
				return errMsg(fmt.Errorf("no downloadable attachment found"))
			}
			var path string
			if body == "/open" {
				path, e = m.app.OpenAttachment(m.ctx, msg)
				if e == nil {
					return statusMsg("Opened " + path)
				}
			} else {
				path, e = m.app.Download(m.ctx, msg)
				if e == nil {
					return statusMsg("Downloaded to " + path)
				}
			}
		default:
			if reply.ID != "" {
				e = m.app.Reply(m.ctx, jid, body, reply)
			} else {
				e = m.app.Send(m.ctx, jid, body)
			}
		}
		if e != nil {
			return errMsg(e)
		}
		v, e := m.app.MessagesLimit(jid, limit)
		if e != nil {
			return errMsg(e)
		}
		return messagesMsg{jid: jid, messages: v}
	}
}

func (m model) visibleChats() []domain.Chat {
	if m.composingNew {
		return m.visibleContacts()
	}
	if m.filter == "" {
		return m.chats
	}
	q := strings.ToLower(m.filter)
	out := make([]domain.Chat, 0, len(m.chats))
	for _, c := range m.chats {
		if strings.Contains(strings.ToLower(chatLabel(c)), q) {
			out = append(out, c)
		}
	}
	return out
}

func (m model) visibleContacts() []domain.Chat {
	out := make([]domain.Chat, 0, len(m.contacts)+1)
	q := strings.ToLower(strings.TrimSpace(m.filter))
	for _, c := range m.contacts {
		if q == "" || strings.Contains(strings.ToLower(chatLabel(c)), q) || strings.Contains(strings.ToLower(c.JID), q) {
			out = append(out, c)
		}
	}
	if phone := phoneFromQuery(m.filter); phone != "" {
		jid := phone + "@s.whatsapp.net"
		found := false
		for _, c := range out {
			if c.JID == jid {
				found = true
				break
			}
		}
		if !found {
			out = append([]domain.Chat{{JID: jid, Name: "+" + phone}}, out...)
		}
	}
	return out
}

func phoneFromQuery(q string) string {
	var b strings.Builder
	for _, r := range q {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	phone := b.String()
	if len(phone) < 8 {
		return ""
	}
	return phone
}

func (m model) listLen() int {
	if m.composingNew {
		return len(m.visibleContacts())
	}
	if len(m.results) > 0 {
		return len(m.results)
	}
	return len(m.visibleChats())
}

func (m model) listChrome() int {
	if m.composingNew || m.filtering || m.filter != "" {
		return 1
	}
	return 0
}

func (m model) listRowHeight() int {
	if m.composingNew {
		return 2
	}
	return 3
}

func (m model) visibleChatCount() int {
	return max(1, (m.bodyHeight()-m.listChrome())/m.listRowHeight())
}

func (m model) visibleStart() int {
	visible := m.visibleChatCount()
	if m.selected >= visible {
		return m.selected - visible + 1
	}
	return 0
}

func (m model) chatIndexAt(y int) int {
	// Header and rule occupy Y=0 and Y=1. The first chat row follows any
	// one-line find or new-chat prompt. Conversation rows are name, preview,
	// then a blank spacer line.
	row := y - (2 + m.listChrome())
	if row < 0 {
		return -1
	}
	return m.visibleStart() + row/m.listRowHeight()
}

func (m model) selectJID(jid string) model {
	if jid == "" {
		return m
	}
	if len(m.results) > 0 {
		for i, result := range m.results {
			if result.ChatJID == jid {
				m.selected = i
				return m
			}
		}
		return m
	}
	for i, chat := range m.visibleChats() {
		if chat.JID == jid {
			m.selected = i
			return m
		}
	}
	return m
}

func (m model) selectedJID() string {
	if m.composingNew {
		contacts := m.visibleContacts()
		if len(contacts) == 0 {
			return ""
		}
		return contacts[clamp(m.selected, len(contacts))].JID
	}
	if len(m.results) > 0 {
		return m.results[clamp(m.selected, len(m.results))].ChatJID
	}
	chats := m.visibleChats()
	if len(chats) == 0 {
		return ""
	}
	return chats[clamp(m.selected, len(chats))].JID
}

func (m model) selectedChat() (domain.Chat, bool) {
	jid := m.selectedJID()
	if jid == "" {
		return domain.Chat{}, false
	}
	for _, c := range m.chats {
		if c.JID == jid {
			return c, true
		}
	}
	for _, c := range m.contacts {
		if c.JID == jid {
			return c, true
		}
	}
	return domain.Chat{JID: jid}, true
}

func (m model) openSelected() (tea.Model, tea.Cmd) {
	if m.composingNew {
		return m.openNewChat()
	}
	jid := m.selectedJID()
	if jid == "" {
		m.active = ""
		m.messages = nil
		return m, nil
	}
	if len(m.results) > 0 {
		m.focusMessageID = m.results[clamp(m.selected, len(m.results))].ID
	} else if m.active != jid {
		m.focusMessageID = ""
		m.replyToID = ""
	}
	if m.active == jid {
		if m.focusMessageID != "" && len(m.messages) > 0 {
			return m.scrollToMessage(m.focusMessageID), nil
		}
		return m, nil
	}
	m.active = jid
	m.messages = nil
	m.messageScroll = 0
	m.messageLimit = 300
	m.historyLoading = false
	m.historyExhausted = false
	if m.focus == focusMessages {
		m.focus = focusChats
	}
	if m.app == nil {
		return m, nil
	}
	return m, tea.Batch(loadMessages(m.app, jid, m.messageLimit), m.markReadCmd(jid))
}

func (m model) openNewChat() (tea.Model, tea.Cmd) {
	chat, ok := m.selectedChat()
	if !ok {
		return m, nil
	}
	m.composingNew = false
	m.filter = ""
	m.active = chat.JID
	m.messages = nil
	m.messageScroll = 0
	m.focus = focusComposer
	m.status = "New chat with " + chatLabel(chat)
	if m.app == nil {
		m.chats = append([]domain.Chat{chat}, m.chats...)
		m.selected = 0
		return m, nil
	}
	if err := m.app.StartChat(chat.JID, chat.Name); err != nil {
		m.err = err
		return m, nil
	}
	m.messageLimit = 300
	m.historyLoading = false
	m.historyExhausted = false
	return m, tea.Batch(loadChats(m.app, m.showArchived), loadMessages(m.app, chat.JID, m.messageLimit))
}

func (m model) attachmentAction(key string) (tea.Model, tea.Cmd) {
	msg, ok := targetAttachmentMessage(m.app, m.messages, m.focusMessageID)
	if !ok {
		if m.focusMessageID != "" {
			m.status = "Selected message has no attachment"
		} else {
			m.status = "No attachment in this chat"
		}
		return m, nil
	}
	if key == "p" {
		att, err := domain.Attachment{}, error(nil)
		if m.app != nil {
			att, err = m.app.Attachment(msg)
		}
		if err != nil {
			att = domain.Attachment{Kind: "attachment", FileName: msg.Body, Caption: msg.Body}
		}
		m.preview = att
		m.previewing = true
		m.focus = focusMessages
		return m, nil
	}
	if m.app == nil {
		return m, nil
	}
	target := msg
	return m, func() tea.Msg {
		if key == "o" {
			path, err := m.app.OpenAttachment(m.ctx, target)
			if err != nil {
				return errMsg(err)
			}
			return statusMsg("Opened " + path)
		}
		path, err := m.app.Download(m.ctx, target)
		if err != nil {
			return errMsg(err)
		}
		return statusMsg("Downloaded to " + path)
	}
}

func pickTargetMessage(msgs []domain.Message, id string) (domain.Message, bool) {
	if len(msgs) == 0 {
		return domain.Message{}, false
	}
	if id != "" {
		for _, msg := range msgs {
			if msg.ID == id {
				return msg, true
			}
		}
	}
	return msgs[len(msgs)-1], true
}

func messageLooksLikeAttachment(a *app.Application, msg domain.Message) bool {
	if a != nil {
		if _, err := a.Attachment(msg); err == nil {
			return true
		}
	}
	body := strings.ToLower(msg.Body)
	return strings.Contains(body, "attachment") || strings.HasPrefix(body, "[image]") || strings.HasPrefix(body, "[video]") || strings.HasPrefix(body, "[audio]") || strings.HasPrefix(body, "[voice]") || strings.HasPrefix(body, "[document]") || strings.HasPrefix(body, "[sticker]") || strings.HasPrefix(body, "[file]")
}

func targetAttachmentMessage(a *app.Application, msgs []domain.Message, id string) (domain.Message, bool) {
	if id != "" {
		msg, ok := pickTargetMessage(msgs, id)
		if ok && messageLooksLikeAttachment(a, msg) {
			return msg, true
		}
		return domain.Message{}, false
	}
	for i := len(msgs) - 1; i >= 0; i-- {
		if messageLooksLikeAttachment(a, msgs[i]) {
			return msgs[i], true
		}
	}
	return domain.Message{}, false
}

func (m model) markReadCmd(jid string) tea.Cmd {
	return func() tea.Msg {
		if e := m.app.MarkRead(m.ctx, jid); e != nil {
			return errMsg(e)
		}
		return loadChats(m.app, m.showArchived)()
	}
}

func clamp(i, n int) int {
	if n <= 0 {
		return 0
	}
	if i < 0 {
		return 0
	}
	if i >= n {
		return n - 1
	}
	return i
}

func cut(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}
	return ansi.Truncate(s, n, "…")
}

func style() lipgloss.Style { return lipgloss.NewStyle() }

func isGroupChat(jid string) bool {
	return strings.HasSuffix(jid, "@g.us")
}

func connectionLabel(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "connected":
		return "Connected"
	case "offline":
		return "Offline, reconnecting"
	case "logged out":
		return "Logged out"
	case "revoked":
		return "Session revoked"
	default:
		return state
	}
}

func connectionProblem(status string) bool {
	s := strings.ToLower(status)
	return strings.Contains(s, "offline") || strings.Contains(s, "logged out") || strings.Contains(s, "revoked")
}

func chatLabel(c domain.Chat) string {
	name := strings.TrimSpace(c.Name)
	identifier := strings.Split(c.JID, "@")[0]
	if isGroupChat(c.JID) {
		if name != "" && !looksLikeID(name) {
			return name
		}
		if len(identifier) > 6 {
			identifier = identifier[len(identifier)-6:]
		}
		if identifier == "" {
			return "group"
		}
		return "group " + identifier
	}
	if name != "" {
		return name
	}
	if strings.HasSuffix(c.JID, "@s.whatsapp.net") && identifier != "" {
		return "+" + identifier
	}
	if strings.HasSuffix(c.JID, "@lid") || identifier == "" {
		return "unknown"
	}
	return "+" + identifier
}

func looksLikeID(s string) bool {
	s = strings.TrimPrefix(strings.TrimSpace(s), "+")
	if len(s) < 8 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func dedupeChats(chats []domain.Chat) []domain.Chat {
	seen := make(map[string]int, len(chats))
	out := make([]domain.Chat, 0, len(chats))
	for _, chat := range chats {
		if chat.JID == "" {
			continue
		}
		if i, ok := seen[chat.JID]; ok {
			if strings.TrimSpace(out[i].Name) == "" && strings.TrimSpace(chat.Name) != "" {
				out[i].Name = chat.Name
			}
			if chat.LastMessageAt.After(out[i].LastMessageAt) {
				out[i].LastMessage = chat.LastMessage
				out[i].LastMessageAt = chat.LastMessageAt
			}
			if chat.Unread > out[i].Unread {
				out[i].Unread = chat.Unread
			}
			out[i].Pinned = out[i].Pinned || chat.Pinned
			continue
		}
		seen[chat.JID] = len(out)
		out = append(out, chat)
	}
	return out
}

func (m model) lookupChat(jid string) domain.Chat {
	for _, c := range m.chats {
		if c.JID == jid {
			return c
		}
	}
	return domain.Chat{JID: jid}
}

func (m model) senderLabel(jid string) string {
	if jid == "" || jid == "me" {
		return "You"
	}
	if chat := m.lookupChat(jid); strings.TrimSpace(chat.Name) != "" {
		return chatLabel(chat)
	}
	if m.app != nil {
		if name := m.app.DisplayName(jid); name != "" {
			return name
		}
	}
	return chatLabel(m.lookupChat(jid))
}

func (m model) termSize() (int, int) {
	w, h := m.width, m.height
	if w <= 0 {
		w = 100
	}
	if h <= 0 {
		h = 30
	}
	return w, h
}

func (m model) leftWidth() int {
	w, _ := m.termSize()
	leftW := 36
	if w < 90 {
		leftW = 30
	}
	if w < 60 {
		leftW = 24
	}
	if leftW > w/2 {
		leftW = max(12, w/3)
	}
	return leftW
}

func (m model) bodyHeight() int {
	_, h := m.termSize()
	return max(4, h-3)
}

func fitPane(s string, width, height int) string {
	return style().
		Width(max(1, width)).
		Height(max(1, height)).
		MaxWidth(max(1, width)).
		MaxHeight(max(1, height)).
		Render(s)
}

func exactLine(s string, width int) string {
	if width <= 0 {
		return ""
	}
	s = ansi.Truncate(s, width, "")
	if gap := width - ansi.StringWidth(s); gap > 0 {
		s += strings.Repeat(" ", gap)
	}
	return s
}

func clipView(s string, width, height int) string {
	raw := strings.Split(s, "\n")
	lines := make([]string, 0, height)
	for _, line := range raw {
		if len(lines) == height {
			break
		}
		lines = append(lines, exactLine(line, width))
	}
	blank := strings.Repeat(" ", max(0, width))
	for len(lines) < height {
		lines = append(lines, blank)
	}
	return strings.Join(lines, "\n")
}

func splitLines(s string) []string {
	if s == "" {
		return []string{""}
	}
	return strings.Split(s, "\n")
}

func (m model) View() string {
	return m.renderWorkspace()
}

func (m model) renderWorkspace() string {
	w, h := m.termSize()
	header := fitPane(m.renderHeader(w), w, 1)
	footer := fitPane(m.renderFooter(w), w, 1)
	bodyH := m.bodyHeight()
	leftW := m.leftWidth()
	rightW := max(8, w-leftW-1)
	left := fitPane(m.renderChatNames(leftW, bodyH), leftW, bodyH)
	right := fitPane(m.renderChatWindow(rightW, bodyH), rightW, bodyH)
	divider := style().Foreground(line).Render(strings.TrimSuffix(strings.Repeat("│\n", bodyH), "\n"))
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, divider, right)
	rule := style().Foreground(line).Render(strings.Repeat("─", w))
	return clipView(lipgloss.JoinVertical(lipgloss.Left, header, rule, body, footer), w, h)
}

func (m model) renderHeader(width int) string {
	brand := style().Foreground(accent).Bold(true).Render("wazzup")
	mode := style().Foreground(muted).Render("  " + m.modeLabel())
	connection := style().Foreground(accent).Render(strings.ToLower(m.status))
	if connectionProblem(m.status) {
		connection = style().Foreground(danger).Render(strings.ToLower(m.status))
	}
	if m.err != nil {
		connection = style().Foreground(danger).Render(cut(m.err.Error(), 36))
	}
	left := brand + mode
	gap := max(1, width-lipgloss.Width(left)-lipgloss.Width(connection)-2)
	return style().Padding(0, 1).Width(width).Render(left + strings.Repeat(" ", gap) + connection)
}

func (m model) modeLabel() string {
	switch {
	case m.showHelp:
		return "help"
	case m.previewing:
		return "preview"
	case m.reacting:
		return "react"
	case m.searching:
		return "search"
	case m.composingNew:
		return "new"
	case m.filtering:
		return "find"
	case m.focus == focusMessages:
		return "read"
	case m.focus == focusComposer:
		return "write"
	default:
		return "chats"
	}
}

func (m model) renderChatNames(width, height int) string {
	var b strings.Builder
	if m.composingNew {
		b.WriteString(style().Foreground(accent).Render(cut("/ "+m.filter+"▌", max(4, width))))
		b.WriteString("\n")
	} else if m.filtering || m.filter != "" {
		b.WriteString(style().Foreground(accent).Render(cut("/ "+m.filter+"▌", max(4, width))))
		b.WriteString("\n")
	}

	entries := m.listEntries(width)
	visible := max(1, (height-m.listChrome())/m.listRowHeight())
	start := m.visibleStart()
	end := min(len(entries), start+visible)
	for i := start; i < end; i++ {
		for j, line := range entries[i] {
			row := exactLine(style().Foreground(dim).Render(line), width)
			if i == m.selected && m.focus == focusChats {
				row = exactLine(style().Foreground(ink).Background(selectBg).Bold(true).Render(line), width)
			} else if i == m.selected {
				row = exactLine(style().Foreground(ink).Render(line), width)
			}
			b.WriteString(row)
			if i < end-1 || j < len(entries[i])-1 {
				b.WriteString("\n")
			}
		}
	}
	if len(entries) == 0 {
		empty := "no chats"
		switch {
		case m.composingNew && m.filter != "":
			empty = "no matches"
		case m.composingNew:
			empty = "type a name or number"
		case m.filter != "":
			empty = "no matches"
		}
		b.WriteString(style().Foreground(muted).Render(empty))
	}
	return fitPane(b.String(), width, height)
}

func (m model) listEntries(width int) [][]string {
	if m.composingNew {
		contacts := m.visibleContacts()
		rows := make([][]string, 0, len(contacts))
		for i, c := range contacts {
			rows = append(rows, []string{m.listRow(chatLabel(c), 0, width, i == m.selected), exactLine("", width)})
		}
		return rows
	}
	if len(m.results) > 0 {
		rows := make([][]string, 0, len(m.results))
		for i, r := range m.results {
			chat := m.lookupChat(r.ChatJID)
			rows = append(rows, m.chatListRow(chatLabel(chat), oneLine(r.Body), r.Timestamp, 0, width, i == m.selected))
		}
		return rows
	}
	chats := m.visibleChats()
	rows := make([][]string, 0, len(chats))
	for i, c := range chats {
		rows = append(rows, m.chatListRow(chatLabel(c), oneLine(c.LastMessage), c.LastMessageAt, c.Unread, width, i == m.selected))
	}
	return rows
}

func (m model) chatListRow(name, preview string, at time.Time, unread int, width int, selected bool) []string {
	mark := "  "
	if selected {
		mark = "› "
	}
	stamp := formatChatTime(at)
	stampW := ansi.StringWidth(stamp)
	gap := 0
	if stampW > 0 {
		gap = 1
	}
	nameW := max(1, width-ansi.StringWidth(mark)-stampW-gap)
	label := cut(name, nameW)
	pad := max(0, nameW-ansi.StringWidth(label))
	top := mark + label + strings.Repeat(" ", pad)
	if stamp != "" {
		top += " " + stamp
	}

	badge := ""
	if unread > 0 {
		badge = fmt.Sprintf("%d", unread)
	}
	badgeW := ansi.StringWidth(badge)
	badgeGap := 0
	if badgeW > 0 {
		badgeGap = 1
	}
	previewMark := "  "
	previewW := max(1, width-ansi.StringWidth(previewMark)-badgeW-badgeGap)
	snippet := cut(preview, previewW)
	previewPad := max(0, previewW-ansi.StringWidth(snippet))
	bottom := previewMark + snippet + strings.Repeat(" ", previewPad)
	if badge != "" {
		bottom += " " + badge
	}
	return []string{exactLine(top, width), exactLine(bottom, width), exactLine("", width)}
}

func (m model) listRow(name string, unread int, width int, selected bool) string {
	mark := "  "
	if selected {
		mark = "› "
	}
	badge := ""
	if unread > 0 {
		badge = fmt.Sprintf("%d", unread)
	}
	badgeW := ansi.StringWidth(badge)
	gap := 0
	if badgeW > 0 {
		gap = 1
	}
	nameW := max(1, width-ansi.StringWidth(mark)-badgeW-gap)
	label := cut(name, nameW)
	pad := max(0, nameW-ansi.StringWidth(label))
	row := mark + label + strings.Repeat(" ", pad)
	if badge != "" {
		row += " " + badge
	}
	return exactLine(row, width)
}

func formatChatTime(at time.Time) string {
	if at.IsZero() || at.Unix() <= 0 {
		return ""
	}
	local := at.Local()
	now := time.Now()
	if sameDay(local, now) {
		return local.Format("15:04")
	}
	if sameDay(local, now.AddDate(0, 0, -1)) {
		return "Yest"
	}
	if local.After(now.AddDate(0, 0, -6)) {
		return local.Format("Mon")
	}
	if local.Year() == now.Year() {
		return local.Format("2 Jan")
	}
	return local.Format("2 Jan 06")
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.Join(strings.Fields(s), " ")
	return s
}

func (m model) renderChatWindow(width, height int) string {
	if m.showHelp {
		return fitPane(m.renderHelp(width, height), width, height)
	}
	if m.searching {
		return fitPane(m.renderSearch(width), width, height)
	}
	if m.previewing {
		return fitPane(m.renderPreview(width), width, height)
	}
	if m.reacting {
		return fitPane(m.renderReact(width), width, height)
	}
	if m.composingNew {
		return fitPane(style().Foreground(muted).Render("pick a contact\nenter opens  esc cancels"), width, height)
	}
	if m.active == "" {
		return fitPane(style().Foreground(muted).Render("no chat"), width, height)
	}

	chat := m.lookupChat(m.active)
	titleStyle := style().Foreground(ink).Bold(true)
	if m.focus == focusMessages || m.focus == focusComposer {
		titleStyle = titleStyle.Foreground(accent)
	}
	inner := max(8, width-1)
	header := titleStyle.Render(cut(chatLabel(chat), inner))
	msgH := max(1, height-3)
	messages := m.renderMessages(inner, msgH)
	composer := m.renderComposer(inner)
	body := lipgloss.JoinVertical(lipgloss.Left,
		header,
		style().Foreground(line).Render(strings.Repeat("─", inner)),
		style().Height(msgH).MaxHeight(msgH).Render(messages),
		composer,
	)
	return fitPane(style().PaddingLeft(1).Render(body), width, height)
}

func (m model) renderMessages(width, height int) string {
	if len(m.messages) == 0 {
		return style().Foreground(muted).Render("empty")
	}
	lines := m.messageLines(width)
	end := len(lines) - m.messageScroll
	if end < 0 {
		end = 0
	}
	if end > len(lines) {
		end = len(lines)
	}
	start := max(0, end-height)
	visible := append([]string{}, lines[start:end]...)
	if m.messageScroll > 0 && start > 0 && len(visible) > 0 {
		visible[0] = style().Foreground(muted).Render(cut("…", width))
	}
	for len(visible) < height {
		visible = append([]string{""}, visible...)
	}
	return strings.Join(visible, "\n")
}

func (m model) messageLines(width int) []string {
	group := isGroupChat(m.active)
	bubbleW := max(16, min(width, width*3/4+8))
	var lines []string
	for _, msg := range m.messages {
		when := "--:--"
		if !msg.Timestamp.IsZero() {
			when = msg.Timestamp.Format("15:04")
		}
		who := "you"
		color := accent
		if !msg.FromMe {
			who = m.senderLabel(msg.SenderJID)
			if !group {
				who = chatLabel(m.lookupChat(m.active))
			}
			color = colorForSender(msg.SenderJID)
		}
		who = cut(who, 14)
		prefixPlain := when + "  " + who
		indent := strings.Repeat(" ", ansi.StringWidth(prefixPlain)+2)
		body := strings.TrimSpace(msg.Body)
		if body == "" {
			body = " "
		}
		wrapW := max(8, bubbleW-ansi.StringWidth(indent))
		wrapped := wrapText(body, wrapW)
		block := make([]string, 0, len(wrapped))
		for i, part := range wrapped {
			if i == 0 {
				line := style().Foreground(muted).Render(when) + "  " + style().Foreground(color).Bold(true).Render(who) + "  " + style().Foreground(ink).Render(part)
				if msg.FromMe {
					line += "  " + tickLabel(msg.Status)
				}
				block = append(block, line)
				continue
			}
			block = append(block, style().Foreground(ink).Render(indent+part))
		}
		if strings.TrimSpace(msg.Reactions) != "" {
			block = append(block, style().Foreground(ink).Render(indent+msg.Reactions))
		}
		selected := m.focusMessageID != "" && msg.ID == m.focusMessageID
		for _, line := range block {
			rendered := line
			if selected {
				rendered = style().Background(selectBg).Render(line)
			}
			if msg.FromMe {
				lines = append(lines, style().Align(lipgloss.Right).Width(width).MaxWidth(width).Render(rendered))
				continue
			}
			lines = append(lines, exactLine(rendered, width))
		}
		lines = append(lines, "")
	}
	return lines
}

func tickLabel(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "read", "played":
		return style().Foreground(accent).Render("✓✓")
	case "delivered", "received":
		return style().Foreground(muted).Render("✓✓")
	default:
		return style().Foreground(muted).Render("✓")
	}
}

func colorForSender(jid string) lipgloss.Color {
	palette := []lipgloss.Color{"#53BDEB", "#E542A3", "#FFBC38", "#A78BFA", "#FF7A59", "#2DD4BF", "#F472B6", "#7DD3FC"}
	var h uint32
	for i := 0; i < len(jid); i++ {
		h = h*33 + uint32(jid[i])
	}
	if len(palette) == 0 {
		return accent
	}
	return palette[int(h)%len(palette)]
}

func wrapText(s string, width int) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	var out []string
	for _, paragraph := range strings.Split(s, "\n") {
		if strings.TrimSpace(paragraph) == "" {
			out = append(out, "")
			continue
		}
		out = append(out, wrapLine(paragraph, width)...)
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

func wrapLine(s string, width int) []string {
	if width <= 0 || ansi.StringWidth(s) <= width {
		return []string{s}
	}
	var out []string
	rest := s
	for ansi.StringWidth(rest) > width {
		part := ansi.Truncate(rest, width, "")
		if part == "" || part == rest {
			break
		}
		if i := strings.LastIndex(part, " "); i > 0 {
			part = part[:i]
		}
		out = append(out, part)
		rest = strings.TrimLeft(rest[len(part):], " ")
	}
	if rest != "" {
		out = append(out, rest)
	}
	if len(out) == 0 {
		return []string{s}
	}
	return out
}

func (m model) renderComposer(width int) string {
	prompt := style().Foreground(muted).Render("> ")
	if m.focus == focusComposer {
		prompt = style().Foreground(accent).Bold(true).Render("> ")
	}
	if reply, ok := m.replyTarget(); ok {
		prompt = style().Foreground(accent).Render("↩ " + cut(oneLine(reply.Body), 16) + " ")
	}
	text := m.input
	if text == "" {
		text = style().Foreground(muted).Render("message")
	} else if m.focus == focusComposer {
		text = style().Foreground(ink).Render(m.input + "▌")
	} else {
		text = style().Foreground(ink).Render(m.input)
	}
	return exactLine(prompt+text, width)
}

func (m model) renderFooter(width int) string {
	keys := "↑↓ move   → read   / find   ^n new   ? help"
	switch {
	case m.showHelp:
		keys = "↑↓ scroll help   esc close"
	case m.previewing:
		keys = "d download   o open   esc close"
	case m.reacting:
		keys = "← → pick   1-9 send   enter send   esc cancel"
	case m.composingNew:
		keys = "↑↓ pick   enter open   esc cancel"
	case m.filtering:
		keys = "↑↓ pick   enter done   esc cancel"
	case m.searching:
		keys = "type   enter search   esc cancel"
	case len(m.results) > 0:
		keys = "↑↓ hit   → read   esc clear"
	case m.focus == focusMessages:
		keys = "↑↓ select   e reply   r react   p preview   o open"
	case m.focus == focusComposer:
		if m.replyToID != "" {
			keys = "enter send reply   esc cancel reply"
		} else {
			keys = "enter send   esc chats   ↑ older"
		}
	}
	return style().Foreground(muted).Padding(0, 1).Width(width).Render(cut(keys, max(8, width-2)))
}

func (m model) helpLines(width int) []string {
	plain := []string{
		"keys",
		"",
		"↑ ↓          move chats, or select a message",
		"← → tab      switch pane",
		"enter        write, send, or reply",
		"/            find a chat",
		"ctrl+n       new chat from contacts",
		"f4           search message text",
		"e            reply to the selected message",
		"p d o        preview, download, open selected attachment",
		"ctrl+p       pin",
		"ctrl+a       archive",
		"f2 f3        archived, pinned",
		"esc          clear or back",
		"ctrl+c       quit",
		"",
		"/file PATH   send a file",
		"/react       pick an emoji reaction",
		"r            react to the selected message",
		"/download    save selected attachment",
		"/open        open selected attachment",
		"",
		"esc or ? closes help",
	}
	lines := make([]string, 0, len(plain)+4)
	inner := max(8, width)
	for i, line := range plain {
		wrapped := wrapText(line, inner)
		if line == "" {
			wrapped = []string{""}
		}
		for _, part := range wrapped {
			switch {
			case i == 0:
				lines = append(lines, style().Foreground(accent).Bold(true).Render(part))
			case line == "esc or ? closes help":
				lines = append(lines, style().Foreground(muted).Render(part))
			default:
				lines = append(lines, style().Foreground(ink).Render(part))
			}
		}
	}
	return lines
}

func (m model) renderHelp(width, height int) string {
	innerW := max(8, width-2)
	innerH := max(1, height-2)
	lines := m.helpLines(innerW)
	start := m.helpScroll
	if start > max(0, len(lines)-innerH) {
		start = max(0, len(lines)-innerH)
	}
	end := min(len(lines), start+innerH)
	visible := append([]string{}, lines[start:end]...)
	if start > 0 && len(visible) > 0 {
		visible[0] = style().Foreground(muted).Render(cut("…", innerW))
	}
	if end < len(lines) && len(visible) > 0 {
		visible[len(visible)-1] = style().Foreground(muted).Render(cut("↓ more shortcuts", innerW))
	}
	for len(visible) < innerH {
		visible = append(visible, "")
	}
	return style().Padding(1, 1).Render(strings.Join(visible, "\n"))
}

func (m model) renderReact(width int) string {
	choices := reactionChoices()
	var row strings.Builder
	for i, emoji := range choices {
		label := " " + emoji + " "
		if i == m.reactIndex {
			row.WriteString(style().Foreground(ink).Background(selectBg).Bold(true).Render(label))
		} else {
			row.WriteString(style().Foreground(ink).Render(label))
		}
	}
	target := "latest message"
	if msg, ok := pickTargetMessage(m.messages, m.focusMessageID); ok {
		if body := oneLine(msg.Body); body != "" {
			target = cut(body, max(8, width-4))
		}
	}
	return style().PaddingLeft(1).Width(max(8, width)).Render(
		style().Foreground(accent).Bold(true).Render("react") +
			"\n" + style().Foreground(muted).Render(target) +
			"\n\n" + row.String() +
			"\n\n" + style().Foreground(muted).Render("← → pick   enter send   esc cancel"),
	)
}

func (m model) renderPreview(width int) string {
	att := m.preview
	kind := att.Kind
	if kind == "" {
		kind = "attachment"
	}
	name := att.FileName
	if name == "" {
		name = kind
	}
	lines := []string{
		style().Foreground(accent).Bold(true).Render("preview"),
		"",
		style().Foreground(ink).Render(kind + "  " + name),
	}
	if att.MimeType != "" {
		lines = append(lines, style().Foreground(ink).Render("Format: "+att.MimeType))
	}
	if att.Size > 0 {
		lines = append(lines, style().Foreground(ink).Render("Size: "+formatSize(att.Size)))
	}
	if strings.TrimSpace(att.Caption) != "" {
		lines = append(lines, "", style().Foreground(ink).Render(cut("Caption: "+att.Caption, max(8, width-4))))
	}
	lines = append(lines, "", style().Foreground(muted).Render("d download   o open   esc close"))
	return style().Padding(1, 1).Width(max(8, width)).Render(strings.Join(lines, "\n"))
}

func formatSize(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (m model) renderSearch(width int) string {
	return style().Width(max(8, width)).Render(
		style().Foreground(accent).Bold(true).Render("search") +
			"\n" + style().Foreground(ink).Render(cut(m.query+"▌", max(4, width))) +
			"\n" + style().Foreground(muted).Render("enter runs   esc cancels"),
	)
}
