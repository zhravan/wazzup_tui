package app

import(
 "context"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "github.com/zhravan/wazzup_tui/internal/domain"
 "github.com/zhravan/wazzup_tui/internal/storage"
 "github.com/zhravan/wazzup_tui/internal/whatsapp"
)
type Application struct{Store *storage.Store;WA *whatsapp.Client}
func New(s *storage.Store,w *whatsapp.Client)*Application{return &Application{s,w}}
func(a *Application)Start(ctx context.Context)error{return a.WA.Connect(ctx)}
func(a *Application)Chats(archived bool)([]domain.Chat,error){return a.Store.Chats(archived)}
func(a *Application)Messages(jid string)([]domain.Message,error){return a.Store.Messages(jid,300)}
func(a *Application)Send(ctx context.Context,jid,body string)error{
 body=strings.TrimSpace(body);if body==""{return fmt.Errorf("message is empty")}
 id,err:=a.WA.SendText(ctx,jid,body);if err!=nil{return err}
 return a.Store.SaveMessage(domain.Message{ID:id,ChatJID:jid,SenderJID:"me",Body:body,Timestamp:domainNow(),FromMe:true,Status:"sent"})
}
func(a *Application)SendFile(ctx context.Context,jid,path,caption string)error{
 id,err:=a.WA.SendFile(ctx,jid,path,caption);if err!=nil{return err}
 return a.Store.SaveMessage(domain.Message{ID:id,ChatJID:jid,SenderJID:"me",Body:"[file] "+filepath.Base(path),Timestamp:domainNow(),FromMe:true,Status:"sent"})
}
func(a *Application)React(ctx context.Context,jid string,m domain.Message,emoji string)error{return a.WA.React(ctx,jid,m.SenderJID,m.ID,emoji)}
func(a *Application)Download(ctx context.Context,m domain.Message)(string,error){
 data,err:=a.WA.DownloadAttachment(ctx,m.Raw);if err!=nil{return "",err}
 dir:=filepath.Join(os.TempDir(),"wazzup-downloads");if err=os.MkdirAll(dir,0700);err!=nil{return "",err}
 path:=filepath.Join(dir,m.ID+".bin");if err=os.WriteFile(path,data,0600);err!=nil{return "",err};return path,nil
}
func(a *Application)SaveIncoming(m domain.Message)error{return a.Store.SaveMessage(m)}
func(a *Application)Search(q string)([]domain.Message,error){return a.Store.Search(q,100)}
func(a *Application)MarkRead(ctx context.Context,jid string)error{
 msgs,err:=a.Store.Messages(jid,300);if err!=nil{return err}
 ids:=[]string{};var sender string;var latest=domainNow()
 for _,m:=range msgs{if !m.FromMe&&m.Status!="read"{ids=append(ids,m.ID);sender=m.SenderJID;if m.Timestamp.After(latest){latest=m.Timestamp}}}
 if len(ids)>0{if err:=a.WA.MarkRead(ctx,jid,sender,ids,latest);err!=nil{return err}}
 return a.Store.MarkRead(jid)
}
func(a *Application)Archive(jid string,v bool)error{return a.Store.SetArchived(jid,v)}
func(a *Application)Pin(jid string,v bool)error{return a.Store.SetPinned(jid,v)}
func(a *Application)SaveChat(c domain.Chat)error{return a.Store.UpsertChat(c)}
func(a *Application)SaveReceipt(chat,id,status string)error{return a.Store.SetStatus(chat,id,status)}
