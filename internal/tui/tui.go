package tui

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/zhravan/wazzup_tui/internal/app"
	"github.com/zhravan/wazzup_tui/internal/domain"
)

type model struct {
	ctx context.Context
	app *app.Application
	chats []domain.Chat
	messages []domain.Message
	results []domain.Message
	selected int
	active string
	input string
	query string
	searching bool
	showArchived bool
	showStarred bool
	chatFocus bool
	messageScroll int
	showHelp bool
	width, height int
	status string
	err error
}

type chatsMsg []domain.Chat
type messagesMsg []domain.Message
type searchMsg []domain.Message
type incomingMsg domain.Event
type errMsg error
type statusMsg string

var (
	accent = lipgloss.Color("#25D366")
	muted = lipgloss.Color("#82909C")
	soft = lipgloss.Color("#18232B")
	panel = lipgloss.Color("#101820")
	white = lipgloss.Color("#E8EEF2")
	subtle = lipgloss.Color("#A8B4BD")
)

func Run(ctx context.Context, a *app.Application, archived bool) error {
	if err := a.Start(ctx); err != nil { return fmt.Errorf("WhatsApp connection: %w", err) }
	m := model{ctx: ctx, app: a, status: "Connected", showArchived: archived, chatFocus: true, width: 100, height: 30}
	p := tea.NewProgram(m, tea.WithAltScreen())
	go func() {
		for {
			select {
			case <-ctx.Done(): return
			case evt, ok := <-a.WA.Events():
				if !ok { return }
				p.Send(incomingMsg(evt))
			}
		}
	}()
	_, err := p.Run()
	return err
}

func (m model) Init() tea.Cmd { return loadChats(m.app, m.showArchived) }
func loadChats(a *app.Application, archived bool) tea.Cmd {
	return func() tea.Msg { v,e:=a.Chats(archived); if e!=nil{return errMsg(e)}; return chatsMsg(v) }
}
func loadMessages(a *app.Application, jid string) tea.Cmd {
	return func() tea.Msg { v,e:=a.Messages(jid); if e!=nil{return errMsg(e)}; return messagesMsg(v) }
}
func searchMessages(a *app.Application, q string) tea.Cmd {
	return func() tea.Msg { v,e:=a.Search(q); if e!=nil{return errMsg(e)}; return searchMsg(v) }
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case tea.KeyMsg:
		key := v.String()
		if m.showHelp {
			if key == "esc" || key == "?" || key == "q" { m.showHelp=false }
			return m,nil
		}
		if m.searching {
			switch key {
			case "esc": m.searching=false; m.query=""; m.results=nil
			case "enter":
				m.searching=false
				if strings.TrimSpace(m.query)!="" { return m,searchMessages(m.app,m.query) }
			case "backspace": if len(m.query)>0 { _,n:=utf8.DecodeLastRuneInString(m.query); m.query=m.query[:len(m.query)-n] }
			default: if v.Type==tea.KeyRunes { m.query+=string(v.Runes) }
			}
			return m,nil
		}
		if m.active!="" && !m.chatFocus {
			switch key {
			case "ctrl+c": return m,tea.Quit
			case "tab","shift+tab","esc": m.chatFocus=true; return m,nil
			case "?": m.showHelp=true; return m,nil
			case "pgup","ctrl+up": m.messageScroll=min(max(0,len(m.messages)-1),m.messageScroll+8); return m,nil
			case "pgdown","ctrl+down": m.messageScroll=max(0,m.messageScroll-8); return m,nil
			case "ctrl+u": m.input=""; return m,nil
			case "backspace":
				if len(m.input)>0 { _,n:=utf8.DecodeLastRuneInString(m.input);m.input=m.input[:len(m.input)-n] }
			case "enter":
				if strings.TrimSpace(m.input)!="" {
					body,jid:=strings.TrimSpace(m.input),m.active;m.input=""
					return m,func() tea.Msg {
						var e error
						switch {
						case strings.HasPrefix(body,"/file "):
							e=m.app.SendFile(m.ctx,jid,strings.Trim(strings.TrimSpace(strings.TrimPrefix(body,"/file ")), "\""),"")
						case strings.HasPrefix(body,"/react "):
							msgs,loadErr:=m.app.Messages(jid);if loadErr!=nil{return errMsg(loadErr)}
							if len(msgs)==0{return errMsg(fmt.Errorf("no message to react to"))}
							e=m.app.React(m.ctx,jid,msgs[len(msgs)-1],strings.TrimSpace(strings.TrimPrefix(body,"/react ")))
						case body=="/download":
							msgs,loadErr:=m.app.Messages(jid);if loadErr!=nil{return errMsg(loadErr)}
							var path string;var lastErr error
							for i:=len(msgs)-1;i>=0;i-- { if len(msgs[i].Raw)>0 { path,lastErr=m.app.Download(m.ctx,msgs[i]);if lastErr==nil{break} } }
							if path=="" { e=fmt.Errorf("no downloadable attachment found: %v",lastErr) }
							if e==nil{return statusMsg("Downloaded to "+path)}
						default: e=m.app.Send(m.ctx,jid,body)
						}
						if e!=nil{return errMsg(e)}
						v,e:=m.app.Messages(jid);if e!=nil{return errMsg(e)};return messagesMsg(v)
					}
				}
			default:
				if v.Type==tea.KeyRunes { m.input+=string(v.Runes) }
			}
			return m,nil
		}
		switch key {
		case "ctrl+c","q": return m,tea.Quit
		case "?": m.showHelp=true
		case "tab","shift+tab": if m.active!="" { m.chatFocus=!m.chatFocus }
		case "/": m.searching=true;m.query="";m.results=nil
		case "j","down":
			if len(m.results)>0 { if m.selected<len(m.results)-1 {m.selected++} } else if m.selected<len(m.chats)-1 {m.selected++}
		case "k","up":
			if len(m.results)>0 { if m.selected>0 {m.selected--} } else if m.selected>0 {m.selected--}
		case "esc":
			if len(m.results)>0 {m.results=nil;m.selected=0;m.status="Connected"}
		case "g": m.selected=0
		case "G": if len(m.chats)>0 {m.selected=len(m.chats)-1}
		case "enter":
			
			if len(m.results)>0 {
				idx:=clamp(m.selected,len(m.results))
				jid:=m.results[idx].ChatJID;m.active=jid;m.chatFocus=false;m.messageScroll=0;m.results=nil
				return m,loadMessages(m.app,jid)
			}
			if len(m.chats)>0 {
				jid:=m.chats[m.selected].JID;m.active=jid;m.chatFocus=false;m.messageScroll=0
				return m,tea.Batch(loadMessages(m.app,jid),func()tea.Msg{if e:=m.app.MarkRead(m.ctx,jid);e!=nil{return errMsg(e)};return loadChats(m.app,m.showArchived)})
			}
		case "a":
			if len(m.chats)>0 {jid:=m.chats[m.selected].JID;if e:=m.app.Archive(jid,true);e!=nil{m.err=e};return m,loadChats(m.app,m.showArchived)}
		case "p":
			if len(m.chats)>0 {c:=m.chats[m.selected];if e:=m.app.Pin(c.JID,!c.Pinned);e!=nil{m.err=e};return m,loadChats(m.app,m.showArchived)}
		case "v": m.showArchived=!m.showArchived;m.showStarred=false;m.selected=0;return m,loadChats(m.app,m.showArchived)
		case "s": m.showStarred=!m.showStarred;m.showArchived=false;m.selected=0;return m,loadChats(m.app,false)
		}
	case chatsMsg:
		m.chats=[]domain.Chat(v)
		if m.showStarred { filtered:=make([]domain.Chat,0,len(m.chats)); for _,chat:=range m.chats { if chat.Pinned { filtered=append(filtered,chat) } }; m.chats=filtered }
		if m.selected>=len(m.chats) {m.selected=max(0,len(m.chats)-1)}
	case messagesMsg: m.messages=[]domain.Message(v); m.messageScroll=0
	case searchMsg:
		m.results=[]domain.Message(v);m.selected=0
		if len(m.results)==0 {m.status="No matching messages"} else {m.status=fmt.Sprintf("%d search results",len(m.results))}
	case incomingMsg:
		e:=domain.Event(v)
		if e.Chat!=nil {if err:=m.app.SaveChat(*e.Chat);err!=nil{m.err=err};return m,loadChats(m.app,m.showArchived)}
		if e.Message!=nil {
			if err:=m.app.SaveIncoming(*e.Message);err!=nil{m.err=err}
			if m.active==e.Message.ChatJID {return m,loadMessages(m.app,m.active)}
			return m,loadChats(m.app,m.showArchived)
		}
		if len(e.ReceiptIDs)>0 {for _,id:=range e.ReceiptIDs{if err:=m.app.SaveReceipt(e.ReceiptChat,id,e.ReceiptStatus);err!=nil{m.err=err}}}
	case statusMsg: m.status=string(v);m.err=nil
	case errMsg: m.err=error(v);m.status="Action failed"
	}
	return m,nil
}

func clamp(i,n int) int {if n<=0{return 0};if i<0{return 0};if i>=n{return n-1};return i}
func cut(s string,n int) string {
	if n<=0{return ""}
	r:=[]rune(s);if len(r)<=n{return s};if n==1{return "…"};return string(r[:n-1])+"…"
}
func style() lipgloss.Style {return lipgloss.NewStyle()}
func (m model) View() string {
	if m.showHelp {return m.renderHelp()}
	if m.searching {return m.renderSearch()}
	if len(m.results)>0 && m.active=="" {return m.renderResults()}
	return m.renderWorkspace()
}

func (m model) renderWorkspace() string {
	w, h := max(40,m.width), max(10,m.height)
	brand := style().Foreground(lipgloss.Color("#55F2A3")).Background(lipgloss.Color("#10251D")).Bold(true).Padding(0,2).Render("Wazzup")
	meta := style().Foreground(muted).Render("WhatsApp TUI")
	connection := style().Foreground(accent).Bold(true).Render("● Connected")
	if m.err != nil { connection = style().Foreground(lipgloss.Color("#FF7777")).Render("● "+cut(m.err.Error(), 30)) }
	header := style().Padding(0,1).Width(w-2).Render(lipgloss.JoinHorizontal(lipgloss.Center,brand,"  │  ",meta,style().Width(max(1,w-48)).Render(""),connection))

	// Always keep exactly two panes. The chat list stays mounted while a
	// conversation is open; each pane is clipped to the current terminal size.
	chatW := max(18,min(38,w*32/100))
	mainW := max(18,w-chatW-3)
	panelH := max(6,h-5)
	rail := m.renderChatRail(chatW,panelH)
	main := m.renderWelcome(mainW,panelH)
	if m.active!="" { main=m.renderConversation(mainW,panelH) }
	body := lipgloss.JoinHorizontal(lipgloss.Top,rail," ",main)
	return lipgloss.JoinVertical(lipgloss.Left,header,style().Foreground(soft).Render(strings.Repeat("─",w)),body,m.renderFooter())
}

func (m model) renderNavigation(width,height int) string {
	var b strings.Builder
	b.WriteString(style().Foreground(lipgloss.Color("#55F2A3")).Bold(true).Render("◉  Wazzup"))
	b.WriteString("\n"+style().Foreground(muted).Render("    WhatsApp TUI"))
	b.WriteString("\n\n"+style().Foreground(soft).Render(strings.Repeat("─",width-6))+"\n")
	items := []struct{label, key string; active bool}{
		{"Chats","c",!m.showArchived && !m.showStarred},
		{"Archived","v",m.showArchived},
		{"Starred","s",m.showStarred},
		{"Help","?",false},
		{"Quit","q",false},
	}
	for i,item := range items {
		label := item.label
		if item.label=="Chats" { label += fmt.Sprintf("  %d",len(m.chats)) }
		if item.active { b.WriteString(style().Foreground(lipgloss.Color("#07130E")).Background(lipgloss.Color("#55F2A3")).Bold(true).Width(width-6).Padding(0,1).Render("● "+label)+"\n")
		} else if m.navFocus && m.navSelected==i { b.WriteString(style().Foreground(white).Background(lipgloss.Color("#302447")).Bold(true).Width(width-6).Padding(0,1).Render("› "+label)+"\n")
		} else { b.WriteString(style().Foreground(subtle).Width(width-6).Padding(0,1).Render("  "+label)+"\n") }
	}
	b.WriteString("\n"+style().Foreground(soft).Render(strings.Repeat("─",width-6)))
	b.WriteString("\n\n"+style().Foreground(accent).Render("● ")+style().Foreground(subtle).Render("WhatsApp linked"))
	return style().Width(width-2).Height(height-2).Padding(1,1).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#554477")).Render(b.String())
}

func (m model) renderChatRail(width,height int) string {
	title := "Chats"
	if m.showArchived { title = "Archived" }
	if m.showStarred { title = "Starred" }
	var b strings.Builder
	b.WriteString(style().Foreground(white).Bold(true).Render(title))
	unread := 0
	for _,c := range m.chats { unread += c.Unread }
	if unread>0 && !m.showArchived { b.WriteString("  "+style().Foreground(accent).Bold(true).Render(fmt.Sprintf("(%d unread)",unread))) }
	b.WriteString("\n"+style().Foreground(muted).Render("/  Search chats or messages"))
	b.WriteString("\n\n")
	visible := max(1,height-6)
	start := 0
	if m.selected>=visible { start=m.selected-visible+1 }
	end := min(len(m.chats),start+visible)
	for i:=start;i<end;i++ {
		chat:=m.chats[i]
		name:=chatLabel(chat)
		preview:=strings.TrimSpace(chat.LastMessage)
		if preview=="" { preview="No messages yet" }
		when:=""
		if !chat.LastMessageAt.IsZero() { when=chat.LastMessageAt.Format("15:04") }
		line1:=cut(name,max(6,width-13))
		if chat.Pinned { line1="★ "+line1 }
		if when!="" { line1 += "  "+when }
		line2:=cut(preview,max(6,width-8))
		row:=line1+"\n"+style().Foreground(muted).Render(line2)
		rowStyle:=style().Width(width-6).Padding(0,1)
		if i==m.selected { rowStyle=rowStyle.Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#55F2A3")).Foreground(white).Bold(true) } else { rowStyle=rowStyle.Foreground(subtle) }
		if chat.Unread>0 { row += "  "+style().Foreground(accent).Bold(true).Render(fmt.Sprint(chat.Unread)) }
		b.WriteString(rowStyle.Render(row)+"\n")
	}
	if len(m.chats)==0 { b.WriteString("\n"+style().Foreground(muted).Render("No conversations here yet.")) }
	borderColor:=lipgloss.Color("#554477"); if m.chatFocus { borderColor=lipgloss.Color("#55F2A3") }; return style().Width(width-2).Height(height-2).Padding(1,1).Border(lipgloss.RoundedBorder()).BorderForeground(borderColor).Render(b.String())
}

func chatLabel(c domain.Chat) string {
	if strings.TrimSpace(c.Name)!="" { return strings.TrimSpace(c.Name) }
	identifier:=strings.Split(c.JID,"@")[0]
	if strings.HasSuffix(c.JID,"@lid") || identifier=="" { return "Unknown contact" }
	return "+"+identifier
}

func (m model) renderWelcome(width,height int) string {
	content:=style().Foreground(muted).Render("INBOX  /  READY")+"\n\n"+
		style().Foreground(white).Bold(true).Render("Select a conversation")+
		"\n"+style().Foreground(subtle).Render("Your messages will appear here.")+
		"\n\n"+style().Foreground(accent).Bold(true).Render("/")+"  Search messages"+
		"\n"+style().Foreground(accent).Bold(true).Render("Tab")+"  Navigate sidebar"+
		"\n"+style().Foreground(accent).Bold(true).Render("?")+"  Keyboard shortcuts"
	return style().Width(width-2).Height(height-2).Padding(2,3).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#554477")).Render(content)
}

func (m model) renderConversation(width,height int) string {
	var b strings.Builder
	name:=m.active
	for _,c:=range m.chats { if c.JID==m.active { name=chatLabel(c); break } }
	titleStyle:=style().Foreground(white).Bold(true)
	if !m.chatFocus { titleStyle=titleStyle.Foreground(accent) }
	b.WriteString(titleStyle.Render(cut(name,width-6)))
	b.WriteString("\n"+style().Foreground(muted).Render("Conversation  ·  "+map[bool]string{true:"Tab to focus chat list",false:"Message pane focused"}[!m.chatFocus]))
	b.WriteString("\n"+style().Foreground(soft).Render(strings.Repeat("─",max(8,width-8)))+"\n")

	composerHeight:=4
	available:=max(1,height-composerHeight-7)
	end:=max(0,len(m.messages)-m.messageScroll)
	start:=max(0,end-available)
	for _,msg:=range m.messages[start:end] {
		when:=msg.Timestamp.Format("15:04")
		bubbleWidth:=max(10,min(width-12,72))
		if msg.FromMe {
			bubble:=style().Foreground(white).Background(lipgloss.Color("#123D2C")).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#2DAD72")).Padding(0,1).Width(bubbleWidth).Render(msg.Body)
			b.WriteString(style().Align(lipgloss.Right).Width(width-6).Render(bubble+"  "+style().Foreground(muted).Render(when+" ✓✓"))+"\n")
		} else {
			b.WriteString(style().Foreground(lipgloss.Color("#C77DFF")).Bold(true).Render(cut(msg.SenderJID,max(8,width/2)))+"  "+style().Foreground(muted).Render(when)+"\n")
			bubble:=style().Foreground(white).Background(lipgloss.Color("#202232")).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#45445C")).Padding(0,1).Width(bubbleWidth).Render(msg.Body)
			b.WriteString(bubble+"\n")
		}
	}
	if len(m.messages)==0 { b.WriteString(style().Foreground(muted).Render("No messages yet. Say hello!\n")) }
	if m.messageScroll>0 { b.WriteString(style().Foreground(muted).Render(fmt.Sprintf("↑ %d older messages · PgUp/PgDn to scroll",m.messageScroll))+"\n") }
	b.WriteString("\n"+style().Foreground(muted).Render("MESSAGE"))
	composerStyle:=style().Foreground(white).Background(lipgloss.Color("#171B2A")).Border(lipgloss.RoundedBorder()).Padding(0,1).Width(max(10,width-8))
	if !m.chatFocus { composerStyle=composerStyle.BorderForeground(lipgloss.Color("#55F2A3")) } else { composerStyle=composerStyle.BorderForeground(lipgloss.Color("#45445C")) }
	b.WriteString("\n"+composerStyle.Render("›  "+m.input+"▌"))
	b.WriteString("\n"+style().Foreground(muted).Render("enter send  ·  /file PATH  ·  /react EMOJI  ·  /download"))
	return style().Width(width-2).Height(height-2).Padding(1,2).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#554477")).Render(b.String())
}

func (m model) renderFooter() string {
	keys:=[]string{"↑/↓ or j/k  Move chats","enter  Open","tab  Switch pane","/  Search","p  Pin","a  Archive","v  Archived","?  Help","q  Quit"}
	if m.active!="" && !m.chatFocus { keys=[]string{"tab/esc  Chat list","enter  Send","pgup/pgdn  Scroll messages","ctrl+u  Clear","?  Help","ctrl+c  Quit"} }
	var b strings.Builder
	for i,k:=range keys { if i>0 { b.WriteString(style().Foreground(soft).Render("  │  ")) }; b.WriteString(style().Foreground(lipgloss.Color("#C9B4FF")).Bold(true).Render(k)) }
	return style().Padding(0,1).Width(max(20,m.width-2)).Render(b.String())
}

func (m model) renderHelp() string {
	lines:=[]string{
		style().Foreground(accent).Bold(true).Render("KEYBOARD SHORTCUTS"),"",
		"↑ / ↓ or j / k       Navigate chats",
		"Tab / shift+tab      Focus sidebar / chat list",
		"enter                Open selected chat / activate sidebar",
		"/                    Search local message history",
		"p                    Pin / unpin selected chat",
		"a                    Archive selected chat",
		"v                    Toggle archived chats",
		"s                    Toggle starred chats",
		"esc                  Back to inbox / close search",
		"q                    Quit","",
		style().Foreground(accent).Render("INSIDE A CONVERSATION"),
		"Type a message       Write in the composer",
		"enter                Send message",
		"/file PATH           Send a file",
		"/react EMOJI         React to latest message",
		"/download            Download latest attachment",
		"ctrl+u               Clear composer",
		"esc                  Return to inbox","",
		style().Foreground(muted).Render("Press ? or esc to close this panel"),
	}
	return style().Foreground(white).Padding(2,4).Render(strings.Join(lines,"\n"))
}
func (m model) renderSearch() string {
	return "\n"+style().Foreground(accent).Bold(true).Render("SEARCH MESSAGES")+
		"\n\n"+style().Foreground(white).Render("/ "+m.query+"▌")+
		"\n\n"+style().Foreground(muted).Render("Type to search your local message history  ·  enter search  ·  esc cancel")
}
func (m model) renderResults() string {
	var b strings.Builder
	b.WriteString(style().Foreground(accent).Bold(true).Render("SEARCH RESULTS")+"\n")
	b.WriteString(style().Foreground(muted).Render("↑/↓ select  ·  enter open conversation  ·  / search again  ·  esc clear")+"\n\n")
	for i,r:=range m.results {
		marker:="  ";if i==m.selected{marker="› "}
		b.WriteString(marker+style().Foreground(muted).Render(r.Timestamp.Format("Jan 02 15:04"))+"  "+style().Foreground(white).Bold(i==m.selected).Render(cut(r.ChatJID,22))+"\n")
		b.WriteString("    "+cut(r.Body,max(10,m.width-10))+"\n\n")
	}
	return b.String()
}
func (m model) renderCompact() string {
	if m.showHelp { return m.renderHelp() }
	if m.searching { return m.renderSearch() }

	width := max(24, m.width-4)
	height := max(6, m.height-5)
	var b strings.Builder

	if m.active != "" {
		name := m.active
		for _, chat := range m.chats {
			if chat.JID == m.active { name = chatLabel(chat); break }
		}
		b.WriteString(style().Foreground(accent).Bold(true).Render(cut(name, width-4)))
		b.WriteString("\n"+style().Foreground(muted).Render("Conversation  ·  esc back"))
		b.WriteString("\n\n")
		visible := max(1, height-8)
		start := max(0, len(m.messages)-visible)
		for _, msg := range m.messages[start:] {
			who := "them"
			if msg.FromMe { who = "you" }
			b.WriteString(style().Foreground(muted).Render(who+" · "+msg.Timestamp.Format("15:04"))+"\n")
			b.WriteString(cut(msg.Body, width-6)+"\n\n")
		}
		if len(m.messages)==0 { b.WriteString(style().Foreground(muted).Render("No messages yet. Say hello!\n\n")) }
		b.WriteString(style().Foreground(accent).Render("MESSAGE")+"\n")
		b.WriteString(style().Foreground(white).Background(lipgloss.Color("#171B2A")).Render("›  "+m.input+"▌"))
		b.WriteString("\n"+style().Foreground(muted).Render("enter send  ·  /file PATH  ·  /react EMOJI  ·  /download"))
	} else {
		unread := 0
		for _, chat := range m.chats { unread += chat.Unread }
		title := "Chats"
		if m.showArchived { title = "Archived" }
		if m.showStarred { title = "Starred" }
		b.WriteString(style().Foreground(accent).Bold(true).Render("WAZZUP")+"  ")
		b.WriteString(style().Foreground(white).Bold(true).Render(title))
		if unread>0 && !m.showArchived { b.WriteString("  "+style().Foreground(accent).Render(fmt.Sprintf("%d unread", unread))) }
		b.WriteString("\n"+style().Foreground(muted).Render("↑/↓ navigate  ·  enter open  ·  / search  ·  tab sections  ·  ? help  ·  q quit"))
		b.WriteString("\n\n")
		visible := max(1, height-5)
		start := 0
		if m.selected>=visible { start=m.selected-visible+1 }
		end := min(len(m.chats), start+visible)
		for i:=start; i<end; i++ {
			chat := m.chats[i]
			marker := "  "
			if i==m.selected { marker = "› " }
			name := chatLabel(chat)
			preview := strings.TrimSpace(chat.LastMessage)
			if preview=="" { preview="No messages yet" }
			when := ""
			if !chat.LastMessageAt.IsZero() { when=chat.LastMessageAt.Format("15:04") }
			line := marker+style().Foreground(white).Bold(i==m.selected).Render(cut(name, max(8,width-24)))
			if when!="" { line += "  "+style().Foreground(muted).Render(when) }
			if chat.Unread>0 { line += "  "+style().Foreground(accent).Bold(true).Render(fmt.Sprint(chat.Unread)) }
			b.WriteString(line+"\n")
			b.WriteString("   "+style().Foreground(muted).Render(cut(preview, max(8,width-8)))+"\n")
		}
		if len(m.chats)==0 { b.WriteString(style().Foreground(muted).Render("No conversations yet.")) }
	}
	panel := style().Width(width-6).Height(height-2).Padding(1,2).Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#554477")).Render(b.String())
	return lipgloss.JoinVertical(lipgloss.Left, panel, m.renderFooter())
}
