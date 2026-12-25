package whatsapp

import (
 "context"
 "fmt"
 "os"
 "sync"

 "github.com/mdp/qrterminal/v3"
 waProto "go.mau.fi/whatsmeow/proto/waE2E"
 "go.mau.fi/whatsmeow"
 "go.mau.fi/whatsmeow/store/sqlstore"
 "go.mau.fi/whatsmeow/types"
 "go.mau.fi/whatsmeow/types/events"
 "github.com/zhravan/wazzup_tui/internal/config"
 "github.com/zhravan/wazzup_tui/internal/domain"
)

type Client struct {
 client *whatsmeow.Client
 container *sqlstore.Container
 events chan domain.Message
 once sync.Once
}

func New(ctx context.Context, cfg config.Config) (*Client,error) {
 container,err:=sqlstore.New(ctx,"sqlite3","file:"+cfg.SessionDB+"?_foreign_keys=on&_journal_mode=WAL",nil)
 if err!=nil{return nil,fmt.Errorf("open WhatsApp session store: %w",err)}
 device,err:=container.GetFirstDevice(ctx)
 if err!=nil{_ = container.Close();return nil,err}
 c:=whatsmeow.NewClient(device,nil)
 out:=&Client{client:c,container:container,events:make(chan domain.Message,512)}
 c.AddEventHandler(func(evt any){
  switch e:=evt.(type){
  case *events.Message:
   if e.Message==nil{return}
   body:=e.Message.GetConversation()
   if body=="" { body=e.Message.GetExtendedTextMessage().GetText() }
   if body=="" { return }
   // Never block the protocol callback on UI or database work.
   select {
   case out.events<-domain.Message{ID:e.Info.ID,ChatJID:e.Info.Chat.String(),SenderJID:e.Info.Sender.String(),Body:body,Timestamp:e.Info.Timestamp,FromMe:e.Info.IsFromMe,Status:"received"}:
   default:
   }
  }
 })
 return out,nil
}

func (c *Client) Events() <-chan domain.Message { return c.events }
func (c *Client) Connect(ctx context.Context) error {
 if c.client.Store.ID==nil {
  qr,err:=c.client.GetQRChannel(ctx);if err!=nil{return err}
  if err=c.client.Connect();err!=nil{return err}
  for {
   select {
   case <-ctx.Done(): c.client.Disconnect();return ctx.Err()
   case evt,ok:=<-qr:
    if !ok{return nil}
    switch evt.Event {
    case "code":
     fmt.Println("\nScan this QR with WhatsApp > Linked Devices > Link a Device")
     if err:=qrterminal.GenerateHalfBlock(evt.Code,qrterminal.L,os.Stdout);err!=nil{return err}
    case "success":
     fmt.Println("WhatsApp linked successfully.")
     return nil
    case "timeout":
     fmt.Println("QR expired; waiting for a new code...")
    case "err":
     return fmt.Errorf("WhatsApp QR pairing failed")
    }
   }
  }
 }
 return c.client.Connect()
}
func (c *Client) SendText(ctx context.Context, chatJID, body string) (string,error) {
 jid,err:=types.ParseJID(chatJID);if err!=nil{return "",err}
 resp,err:=c.client.SendMessage(ctx,jid,&waProto.Message{Conversation:&body})
 if err!=nil{return "",err}
 return string(resp.ID),nil
}
func (c *Client) Close() error {
 c.once.Do(func(){c.client.Disconnect();_ = c.container.Close();close(c.events)})
 return nil
}
