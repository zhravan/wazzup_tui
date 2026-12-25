package tui

import (
 "context"
 "fmt"
 "strings"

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
 status string
 err error
}
type chatsMsg []domain.Chat
type messagesMsg []domain.Message
type searchMsg []domain.Message
type incomingMsg domain.Event
type errMsg error
type statusMsg string

func Run(ctx context.Context, a *app.Application, archived bool) error {
 if err := a.Start(ctx); err != nil { return fmt.Errorf("WhatsApp connection: %w", err) }
 m := model{ctx:ctx, app:a, status:"Connected", showArchived:archived}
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
 switch v:=msg.(type) {
 case tea.KeyMsg:
  key:=v.String()
  if m.searching {
   switch key {
   case "esc": m.searching=false; m.query=""; m.results=nil
   case "enter": m.searching=false; return m,searchMessages(m.app,m.query)
   case "backspace": if len(m.query)>0 { m.query=m.query[:len(m.query)-1] }
   default: if v.Type==tea.KeyRunes { m.query+=string(v.Runes) }
   }
   return m,nil
  }
  if m.active!="" {
   switch key {
   case "ctrl+c": return m,tea.Quit
   case "esc": m.active=""; m.input=""; return m,loadChats(m.app,m.showArchived)
   case "backspace": if len(m.input)>0 { m.input=m.input[:len(m.input)-1] }
   case "enter":
    if strings.TrimSpace(m.input)!="" {
     body,jid:=strings.TrimSpace(m.input),m.active; m.input=""
     return m,func() tea.Msg {
      var e error
      switch {
      case strings.HasPrefix(body,"/file "):
       e=m.app.SendFile(m.ctx,jid,strings.Trim(strings.TrimSpace(strings.TrimPrefix(body,"/file ")),"\""),"")
      case strings.HasPrefix(body,"/react "):
       msgs,loadErr:=m.app.Messages(jid);if loadErr!=nil{return errMsg(loadErr)}
       if len(msgs)==0{return errMsg(fmt.Errorf("no message to react to"))}
       e=m.app.React(m.ctx,jid,msgs[len(msgs)-1],strings.TrimSpace(strings.TrimPrefix(body,"/react ")))
      case body=="/download":
       msgs,loadErr:=m.app.Messages(jid);if loadErr!=nil{return errMsg(loadErr)}
       var path string
       var lastErr error
       for i:=len(msgs)-1;i>=0;i-- { if len(msgs[i].Raw)>0 { path,lastErr=m.app.Download(m.ctx,msgs[i]);if lastErr==nil { break } } }
       if path=="" { e=fmt.Errorf("no downloadable attachment found: %v",lastErr) }
       if e==nil { return statusMsg("Downloaded to "+path) }
      default:
       e=m.app.Send(m.ctx,jid,body)
      }
      if e!=nil{return errMsg(e)}
      v,e:=m.app.Messages(jid);if e!=nil{return errMsg(e)};return messagesMsg(v)
     }
    }
   default: if v.Type==tea.KeyRunes { m.input+=string(v.Runes) }
   }
   return m,nil
  }
  switch key {
  case "ctrl+c","q": return m,tea.Quit
  case "/": m.searching=true; m.query=""; return m,nil
  case "j","down": if m.selected<len(m.chats)-1 { m.selected++ }
  case "k","up": if m.selected>0 { m.selected-- }
  case "enter":
   if len(m.chats)>0 {
    jid:=m.chats[m.selected].JID; m.active=jid
    return m,tea.Batch(loadMessages(m.app,jid),func() tea.Msg { if e:=m.app.MarkRead(m.ctx,jid); e!=nil{return errMsg(e)}; return loadChats(m.app,m.showArchived) })
   }
  case "a":
   if len(m.chats)>0 { jid:=m.chats[m.selected].JID; if e:=m.app.Archive(jid,true);e!=nil{m.err=e};return m,loadChats(m.app,m.showArchived) }
  case "p":
   if len(m.chats)>0 { c:=m.chats[m.selected];if e:=m.app.Pin(c.JID,!c.Pinned);e!=nil{m.err=e};return m,loadChats(m.app,m.showArchived) }
  case "v": m.showArchived=!m.showArchived;m.selected=0;return m,loadChats(m.app,m.showArchived)
  }
 case chatsMsg:
  m.chats=[]domain.Chat(v)
  if m.selected>=len(m.chats) { m.selected=max(0,len(m.chats)-1) }
 case messagesMsg: m.messages=[]domain.Message(v)
 case searchMsg: m.results=[]domain.Message(v);m.active="";m.status=fmt.Sprintf("%d search results",len(m.results))
 case incomingMsg:
  e:=domain.Event(v)
  if e.Chat!=nil { if err:=m.app.SaveChat(*e.Chat);err!=nil{m.err=err};return m,loadChats(m.app,m.showArchived) }
  if e.Message!=nil {
   if err:=m.app.SaveIncoming(*e.Message);err!=nil{m.err=err}
   if m.active==e.Message.ChatJID { return m,loadMessages(m.app,m.active) }
   return m,loadChats(m.app,m.showArchived)
  }
  if len(e.ReceiptIDs)>0 { for _,id:=range e.ReceiptIDs { if err:=m.app.SaveReceipt(e.ReceiptChat,id,e.ReceiptStatus);err!=nil{m.err=err} } }
 case statusMsg: m.status=string(v);m.err=nil
 case errMsg: m.err=error(v);m.status="Action failed"
 }
 return m,nil
}
func (m model) View() string {
 title:=lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#54D9A1")).Render("wazzup")
 status:=lipgloss.NewStyle().Foreground(lipgloss.Color("#8BABB7")).Render(m.status)
 if m.err!=nil { status=lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Render(m.err.Error()) }
 var b strings.Builder
 b.WriteString(title+"  "+status+"\n")
 if m.searching { b.WriteString("\nSEARCH  / "+m.query+"▌  enter search · esc cancel\n");return b.String() }
 if len(m.results)>0 { b.WriteString("\nSEARCH RESULTS  / search again · esc clear\n");for _,r:=range m.results{b.WriteString(fmt.Sprintf("%s  %s  %s\n",r.Timestamp.Format("2006-01-02 15:04"),r.ChatJID,r.Body))};return b.String() }
 if m.active=="" {
  label:="INBOX";if m.showArchived{label="ARCHIVED"}
  b.WriteString("\n"+label+"  ·  j/k navigate  enter open  / search  p pin  a archive  v archived  q quit\n")
  for i,c:=range m.chats { cursor:="  ";if i==m.selected{cursor="› "};name:=c.Name;if name==""{name=c.JID};pin:="";if c.Pinned{pin="★ "};unread:="";if c.Unread>0{unread=fmt.Sprintf(" [%d]",c.Unread)};b.WriteString(fmt.Sprintf("%s%s%-24s%s %s\n",cursor,pin,name,unread,c.LastMessage)) }
  if len(m.chats)==0 { b.WriteString("\nNo synced chats yet. Waiting for WhatsApp history sync.\n") }
  return b.String()
 }
 b.WriteString("\n"+m.active+"  ·  esc back\n\n")
 for _,msg:=range m.messages { who:=msg.SenderJID;if msg.FromMe{who="you"};b.WriteString(fmt.Sprintf("%s  %s  %s\n",msg.Timestamp.Format("15:04"),who,msg.Body)) }
 b.WriteString("\n> "+m.input+"▌\n\nEnter send · /file PATH · /react EMOJI · /download · Esc back")
 return b.String()
}
