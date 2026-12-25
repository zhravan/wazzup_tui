package tui

import(
 "context"
 "fmt"
 "strings"
 "time"
 tea "github.com/charmbracelet/bubbletea"
 "github.com/charmbracelet/lipgloss"
 "github.com/zhravan/wazzup_tui/internal/app"
 "github.com/zhravan/wazzup_tui/internal/domain"
)
type model struct{ctx context.Context;app *app.Application;chats []domain.Chat;messages []domain.Message;results []domain.Message;selected int;active string;input string;query string;searching bool;showArchived bool;status string;err error}
type chatsMsg []domain.Chat
type messagesMsg []domain.Message
type searchMsg []domain.Message
type incomingMsg domain.Event
type errMsg error
func Run(ctx context.Context,a *app.Application,archived bool)error{
 if err:=a.Start(ctx);err!=nil{return fmt.Errorf("WhatsApp connection: %w",err)}
 m:=model{ctx:ctx,app:a,status:"Connected",showArchived:archived}
 p:=tea.NewProgram(m,tea.WithAltScreen())
 go func(){for{select{case<-ctx.Done():return;case evt,ok:=<-a.WA.Events():if !ok{return};p.Send(incomingMsg(evt))}}}()
 _,err:=p.Run();return err
}
func(m model)Init()tea.Cmd{return loadChats(m.app,m.showArchived)}
func loadChats(a *app.Application,archived bool)tea.Cmd{return func()tea.Msg{v,e:=a.Chats(archived);if e!=nil{return errMsg(e)};return chatsMsg(v)}}
func loadMessages(a *app.Application,jid string)tea.Cmd{return func()tea.Msg{v,e:=a.Messages(jid);if e!=nil{return errMsg(e)};return messagesMsg(v)}}
func search(a *app.Application,q string)tea.Cmd{return func()tea.Msg{v,e:=a.Search(q);if e!=nil{return errMsg(e)};return searchMsg(v)}}
func(m model)Update(msg tea.Msg)(tea.Model,tea.Cmd){
 switch v:=msg.(type){
 case tea.KeyMsg:
  key:=v.String()
  if m.active!=""{
   switch key{
   case "ctrl+c":return m,tea.Quit
   case "esc":m.active="";m.input="";return m,nil
   case "backspace":if len(m.input)>0{m.input=m.input[:len(m.input)-1]}
   case "enter":
    if strings.TrimSpace(m.input)!=""{body:=m.input;jid:=m.active;m.input="";return m,func()tea.Msg{if e:=m.app.Send(m.ctx,jid,body);e!=nil{return errMsg(e)};v,e:=m.app.Messages(jid);if e!=nil{return errMsg(e)};return messagesMsg(v)}}
   default:if v.Type==tea.KeyRunes{m.input+=string(v.Runes)}
   }
   return m,nil
  }
  switch key{
  case "ctrl+c","q":return m,tea.Quit
  case "/":m.searching=true;m.query="";return m,nil
  case "j","down":if m.selected<len(m.chats)-1{m.selected++}
  case "k","up":if m.selected>0{m.selected--}
  case "enter":if len(m.chats)>0{m.active=m.chats[m.selected].JID;return m,tea.Batch(loadMessages(m.app,m.active),func()tea.Msg{if e:=m.app.MarkRead(m.ctx,m.active);e!=nil{return errMsg(e)};return loadChats(m.app,m.showArchived)})}
  case "a":if len(m.chats)>0{jid:=m.chats[m.selected].JID;if e:=m.app.Archive(jid,true);e!=nil{m.err=e};return m,loadChats(m.app,m.showArchived)}
  case "p":if len(m.chats)>0{c:=m.chats[m.selected];if e:=m.app.Pin(c.JID,!c.Pinned);e!=nil{m.err=e};return m,loadChats(m.app,m.showArchived)}
  case "v":m.showArchived=!m.showArchived;m.selected=0;return m,loadChats(m.app,m.showArchived)
  }
