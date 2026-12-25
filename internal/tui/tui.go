package tui

import (
 "context"
 "fmt"
 "strings"
 "time"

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
 selected int
 active string
 input string
 status string
 err error
}

type incomingMsg domain.Message
type chatsMsg []domain.Chat
type messagesMsg []domain.Message
type errMsg error

func Run(ctx context.Context,a *app.Application)error{
 // Pair before entering the alternate-screen TUI so the QR remains visible.
 if err:=a.Start(ctx);err!=nil{return fmt.Errorf("WhatsApp connection: %w",err)}
 m:=model{ctx:ctx,app:a,status:"Connected"}
 p:=tea.NewProgram(m,tea.WithAltScreen())
 go func(){for{select{case <-ctx.Done():return;case msg,ok:=<-a.WA.Events():if !ok{return};p.Send(incomingMsg(msg))}}}()
 _,err:=p.Run();return err
}
func (m model) Init()tea.Cmd{return loadChats(m.app)}
func loadChats(a *app.Application)tea.Cmd{return func()tea.Msg{v,e:=a.Chats();if e!=nil{return errMsg(e)};return chatsMsg(v)}}
func loadMessages(a *app.Application,jid string)tea.Cmd{return func()tea.Msg{v,e:=a.Messages(jid);if e!=nil{return errMsg(e)};return messagesMsg(v)}}
func (m model) Update(msg tea.Msg)(tea.Model,tea.Cmd){
 switch v:=msg.(type){
 case tea.KeyMsg:
  switch v.String(){
  case "ctrl+c","q":return m,tea.Quit
  case "j","down":if m.active==""&&m.selected<len(m.chats)-1{m.selected++}
  case "k","up":if m.active==""&&m.selected>0{m.selected--}
  case "enter":if m.active==""&&len(m.chats)>0{m.active=m.chats[m.selected].JID;return m,loadMessages(m.app,m.active)}
  case "esc":m.active="";m.input=""
  case "backspace":if len(m.input)>0{m.input=m.input[:len(m.input)-1]}
  case "ctrl+enter":
   if m.active!=""&&strings.TrimSpace(m.input)!=""{
    body:=m.input;jid:=m.active;m.input=""
    return m,func()tea.Msg{if e:=m.app.Send(m.ctx,jid,body);e!=nil{return errMsg(e)};v,e:=m.app.Messages(jid);if e!=nil{return errMsg(e)};return messagesMsg(v)}
   }
  default:
   if m.active!=""&&v.Type==tea.KeyRunes{m.input+=string(v.Runes)}
  }
 case chatsMsg:m.chats=[]domain.Chat(v)
 case messagesMsg:m.messages=[]domain.Message(v)
 case incomingMsg:
  if err:=m.app.SaveIncoming(domain.Message(v));err!=nil{m.err=err}
  if m.active==v.ChatJID{return m,loadMessages(m.app,m.active)}
  return m,loadChats(m.app)
 case errMsg:m.err=error(v);m.status="Connection or storage error"
 }
 return m,nil
}
func (m model) View()string{
 title:=lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#54D9A1")).Render("wazzup")
 status:=lipgloss.NewStyle().Foreground(lipgloss.Color("#8BABB7")).Render(m.status)
 if m.err!=nil{status=lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B")).Render(m.err.Error())}
 if m.active==""{
  var b strings.Builder
  b.WriteString(title+"  "+status+"\n\n")
  b.WriteString("INBOX  ·  j/k navigate  enter open  q quit\n")
  for i,c:=range m.chats{cursor:="  ";if i==m.selected{cursor="› "};name:=c.Name;if name==""{name=c.JID};b.WriteString(fmt.Sprintf("%s%-28s %s\n",cursor,name,c.LastMessage))}
  if len(m.chats)==0{b.WriteString("\nNo conversations cached yet. Incoming chats will appear here.\n")}
  return b.String()
 }
 var b strings.Builder
 b.WriteString(title+"  "+m.active+"  esc back\n\n")
 for _,msg:=range m.messages{who:=msg.SenderJID;if msg.FromMe{who="you"};b.WriteString(fmt.Sprintf("%s  %s\n",who,msg.Body))}
 b.WriteString("\n"+lipgloss.NewStyle().Foreground(lipgloss.Color("#54D9A1")).Render("> ")+m.input)
 b.WriteString("\n\nCtrl+Enter send · Esc back · q quit")
 return b.String()
}
