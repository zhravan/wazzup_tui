package storage

import (
 "database/sql"
 "fmt"
 "strings"
 "time"

 _ "github.com/mattn/go-sqlite3"
 "github.com/zhravan/wazzup_tui/internal/domain"
)
type Store struct{DB *sql.DB}
func Open(path string)(*Store,error){
 db,err:=sql.Open("sqlite3","file:"+path+"?_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000");if err!=nil{return nil,err};db.SetMaxOpenConns(1)
 schema:=[]string{
  `CREATE TABLE IF NOT EXISTS chats(jid TEXT PRIMARY KEY,name TEXT NOT NULL DEFAULT '',last_message TEXT NOT NULL DEFAULT '',last_message_at INTEGER NOT NULL DEFAULT 0,unread INTEGER NOT NULL DEFAULT 0,archived INTEGER NOT NULL DEFAULT 0,pinned INTEGER NOT NULL DEFAULT 0)`,
  `CREATE TABLE IF NOT EXISTS messages(id TEXT NOT NULL,chat_jid TEXT NOT NULL,sender_jid TEXT NOT NULL DEFAULT '',body TEXT NOT NULL DEFAULT '',timestamp INTEGER NOT NULL,from_me INTEGER NOT NULL DEFAULT 0,status TEXT NOT NULL DEFAULT 'received',PRIMARY KEY(chat_jid,id))`,
  `CREATE INDEX IF NOT EXISTS idx_messages_chat_time ON messages(chat_jid,timestamp)`,
  `CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(chat_jid UNINDEXED,message_id UNINDEXED,body)`,
 }
 for _,q:=range schema{if _,err=db.Exec(q);err!=nil{db.Close();return nil,err}}
 // Upgrade databases created by early Wazzup builds.
 for _,q:=range []string{`ALTER TABLE chats ADD COLUMN archived INTEGER NOT NULL DEFAULT 0`,`ALTER TABLE chats ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0`}{if _,err=db.Exec(q);err!=nil&&!strings.Contains(strings.ToLower(err.Error()),"duplicate column"){db.Close();return nil,err}}
 return &Store{db},nil
}
func(s *Store)Close()error{return s.DB.Close()}
func(s *Store)UpsertChat(c domain.Chat)error{
 _,err:=s.DB.Exec(`INSERT INTO chats(jid,name,unread,archived,pinned) VALUES(?,?,?,?,?) ON CONFLICT(jid) DO UPDATE SET name=CASE WHEN excluded.name='' THEN chats.name ELSE excluded.name END,unread=MAX(chats.unread,excluded.unread)`,c.JID,c.Name,c.Unread,c.Archived,c.Pinned);return err
}
func(s *Store)SaveMessage(m domain.Message)error{
 tx,err:=s.DB.Begin();if err!=nil{return err};defer tx.Rollback()
 res,err:=tx.Exec(`INSERT INTO messages(id,chat_jid,sender_jid,body,timestamp,from_me,status) VALUES(?,?,?,?,?,?,?) ON CONFLICT(chat_jid,id) DO NOTHING`,m.ID,m.ChatJID,m.SenderJID,m.Body,m.Timestamp.Unix(),m.FromMe,m.Status);if err!=nil{return err}
 n,_:=res.RowsAffected()
 if n>0&&m.Body!=""{if _,err=tx.Exec(`INSERT INTO messages_fts(chat_jid,message_id,body) VALUES(?,?,?)`,m.ChatJID,m.ID,m.Body);err!=nil{return err}}
 unread:=0;if !m.FromMe{unread=1}
 _,err=tx.Exec(`INSERT INTO chats(jid,last_message,last_message_at,unread) VALUES(?,?,?,?) ON CONFLICT(jid) DO UPDATE SET last_message=CASE WHEN excluded.last_message_at>=chats.last_message_at THEN excluded.last_message ELSE chats.last_message END,last_message_at=MAX(chats.last_message_at,excluded.last_message_at),unread=chats.unread+?`,m.ChatJID,m.Body,m.Timestamp.Unix(),unread,unread);if err!=nil{return err}
 return tx.Commit()
}
func(s *Store)Chats(includeArchived bool)([]domain.Chat,error){
 q:=`SELECT jid,name,last_message,last_message_at,unread,archived,pinned FROM chats`;if !includeArchived{q+=` WHERE archived=0`};q+=` ORDER BY pinned DESC,last_message_at DESC,jid`
 rows,err:=s.DB.Query(q);if err!=nil{return nil,err};defer rows.Close();var out []domain.Chat
 for rows.Next(){var c domain.Chat;var ts int64;if err:=rows.Scan(&c.JID,&c.Name,&c.LastMessage,&ts,&c.Unread,&c.Archived,&c.Pinned);err!=nil{return nil,err};c.LastMessageAt=time.Unix(ts,0);out=append(out,c)}
 return out,rows.Err()
}
func(s *Store)Messages(jid string,limit int)([]domain.Message,error){
 rows,err:=s.DB.Query(`SELECT id,chat_jid,sender_jid,body,timestamp,from_me,status FROM messages WHERE chat_jid=? ORDER BY timestamp DESC LIMIT ?`,jid,limit);if err!=nil{return nil,err};defer rows.Close();var out []domain.Message
 for rows.Next(){var m domain.Message;var ts int64;if err:=rows.Scan(&m.ID,&m.ChatJID,&m.SenderJID,&m.Body,&ts,&m.FromMe,&m.Status);err!=nil{return nil,err};m.Timestamp=time.Unix(ts,0);out=append(out,m)}
 for i,j:=0,len(out)-1;i<j;i,j=i+1,j-1{out[i],out[j]=out[j],out[i]};return out,rows.Err()
}
func(s *Store)Search(q string,limit int)([]domain.Message,error){
 q=strings.TrimSpace(q);if q==""{return nil,fmt.Errorf("search query is empty")}
 rows,err:=s.DB.Query(`SELECT m.id,m.chat_jid,m.sender_jid,m.body,m.timestamp,m.from_me,m.status FROM messages_fts f JOIN messages m ON m.id=f.message_id AND m.chat_jid=f.chat_jid WHERE messages_fts MATCH ? ORDER BY m.timestamp DESC LIMIT ?`,q,limit);if err!=nil{return nil,err};defer rows.Close();var out []domain.Message
 for rows.Next(){var m domain.Message;var ts int64;if err:=rows.Scan(&m.ID,&m.ChatJID,&m.SenderJID,&m.Body,&ts,&m.FromMe,&m.Status);err!=nil{return nil,err};m.Timestamp=time.Unix(ts,0);out=append(out,m)};return out,rows.Err()
}
func(s *Store)MarkRead(jid string)error{_,err:=s.DB.Exec(`UPDATE chats SET unread=0 WHERE jid=?`,jid);return err}
func(s *Store)SetArchived(jid string,v bool)error{_,err:=s.DB.Exec(`UPDATE chats SET archived=? WHERE jid=?`,v,jid);return err}
func(s *Store)SetPinned(jid string,v bool)error{_,err:=s.DB.Exec(`UPDATE chats SET pinned=? WHERE jid=?`,v,jid);return err}
func(s *Store)SetStatus(chat,id,status string)error{_,err:=s.DB.Exec(`UPDATE messages SET status=? WHERE chat_jid=? AND id=?`,status,chat,id);return err}
