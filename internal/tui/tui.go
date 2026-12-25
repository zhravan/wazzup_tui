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

type tickMsg time.Time
type incomingMsg domain.Message
type chatsMsg []domain.Chat
type messagesMsg []domain.Message
type errMsg error

func Run(ctx context.Context,a *app.Application)error{
 m:=model{ctx:ctx,app:a,status:"Connecting to WhatsApp…"}
 p:=tea.NewProgram(m,tea.WithAltScreen())
 go func(){if err:=a.Start(ctx);err!=nil{p.Send(errMsg(err))}}()
 go func(){for{select{case <-ctx.Done():return;case msg,ok:=<-a.WA.Events():if !ok{return};p.Send(incomingMsg(msg))}}}()
 _,err:=p.Run();return err
}
func (m model) Init()tea.Cmd{return tea.Batch(loadChats(m.app),tea.Tick(time.Second*2,func(t time.Time)tea.Msg{return tickMsg(t)}))}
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
  case "enter": 
  default:
   if m.active!="" {if v.Type==tea.KeyRunes{m.input+=string(v.Runes)}}
  }
  if v.String()=="ctrl+enter"&&m.active!=""&&strings.TrimSpace(m.input)!=""{
   body:=m.input;m.input="";return m,func()tea.Msg{if e:=m.app.Send(m.ctx,m.active,body);e!=nil{return errMsg(e)};return loadMessages(m.app,m.active)()}
  }
 case chatsMsg:m.chats=[]domain.Chat(v)
 case messagesMsg:m.messages=[]domain.Message(v)
 case incomingMsg:
  _=m.app.SaveIncoming(domain.Message(v))
  if m.active==v.ChatJID{return m,loadMessages(m.app,m.active)}
  return m,loadChats(m.app)
 case errMsg:m.err=error(v);m.status="Connection or storage error"
 case tickMsg:return m,tea.Tick(time.Second*2,func(t time.Time)tea.Msg{return tickMsg(t)})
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
  if len(m.chats)==0{b.WriteString("\nNo conversations cached yet. Pair WhatsApp and wait for messages/history sync.\n")}
  return b.String()
 }
 var b strings.Builder
 b.WriteString(title+"  "+m.active+"  esc back\n\n")
 for _,msg:=range m.messages{who:=msg.SenderJID;if msg.FromMe{who="you"};b.WriteString(fmt.Sprintf("%s  %s\n",who,msg.Body))}
 b.WriteString("\n"+lipgloss.NewStyle().Foreground(lipgloss.Color("#54D9A1")).Render("> ")+m.input)
 b.WriteString("\n\nEnter send is reserved; Ctrl+Enter sends. q quit.")
 return b.String()
}
