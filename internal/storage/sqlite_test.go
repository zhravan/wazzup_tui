package storage

import(
 "path/filepath"
 "testing"
 "time"
 "github.com/zhravan/wazzup_tui/internal/domain"
)
func TestSaveMessageDeduplicatesAndIndexes(t *testing.T){
 s,err:=Open(filepath.Join(t.TempDir(),"test.db"));if err!=nil{t.Fatal(err)};defer s.Close()
 m:=domain.Message{ID:"m1",ChatJID:"123@s.whatsapp.net",SenderJID:"123@s.whatsapp.net",Body:"hello from wazzup",Timestamp:time.Unix(1700000000,0),Status:"received"}
 if err=s.SaveMessage(m);err!=nil{t.Fatal(err)}
 if err=s.SaveMessage(m);err!=nil{t.Fatal(err)}
 chats,err:=s.Chats(false);if err!=nil{t.Fatal(err)}
 if len(chats)!=1||chats[0].Unread!=1{t.Fatalf("expected one unread chat, got %#v",chats)}
 msgs,err:=s.Search("hello",10);if err!=nil{t.Fatal(err)}
 if len(msgs)!=1||msgs[0].ID!="m1"{t.Fatalf("expected one indexed message, got %#v",msgs)}
}
func TestArchivePinAndMarkRead(t *testing.T){
 s,err:=Open(filepath.Join(t.TempDir(),"test.db"));if err!=nil{t.Fatal(err)};defer s.Close()
 if err=s.UpsertChat(domain.Chat{JID:"c1",Name:"Test"});err!=nil{t.Fatal(err)}
 if err=s.SetPinned("c1",true);err!=nil{t.Fatal(err)}
 if err=s.SetArchived("c1",true);err!=nil{t.Fatal(err)}
 active,_:=s.Chats(false);all,_:=s.Chats(true)
 if len(active)!=0||len(all)!=1||!all[0].Pinned||!all[0].Archived{t.Fatalf("unexpected chat state: %#v %#v",active,all)}
 if err=s.MarkRead("c1");err!=nil{t.Fatal(err)}
}
