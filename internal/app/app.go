package app

import (
 "context"
 "fmt"

 "github.com/zhravan/wazzup_tui/internal/domain"
 "github.com/zhravan/wazzup_tui/internal/storage"
 "github.com/zhravan/wazzup_tui/internal/whatsapp"
)

type Application struct { Store *storage.Store; WA *whatsapp.Client }
func New(s *storage.Store,w *whatsapp.Client)*Application{return &Application{Store:s,WA:w}}
func (a *Application) Start(ctx context.Context) error { return a.WA.Connect(ctx) }
func (a *Application) Chats()([]domain.Chat,error){return a.Store.Chats()}
func (a *Application) Messages(jid string)([]domain.Message,error){return a.Store.Messages(jid,200)}
func (a *Application) Send(ctx context.Context,jid,body string)error{
 id,err:=a.WA.SendText(ctx,jid,body);if err!=nil{return err}
 return a.Store.SaveMessage(domain.Message{ID:id,ChatJID:jid,SenderJID:"me",Body:body,Timestamp:domainNow(),FromMe:true,Status:"sent"})
}
func (a *Application) SaveIncoming(m domain.Message)error{return a.Store.SaveMessage(m)}
func (a *Application) Search(q string)([]domain.Message,error){if q==""{return nil,fmt.Errorf("search query is empty")};return a.Store.Search(q,100)}
