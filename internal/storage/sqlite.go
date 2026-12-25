package storage

import (
 "database/sql"
 "time"

 _ "github.com/mattn/go-sqlite3"
 "github.com/zhravan/wazzup_tui/internal/domain"
)

type Store struct { DB *sql.DB }

func Open(path string) (*Store, error) {
 db, err := sql.Open("sqlite3", "file:"+path+"?_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000")
 if err != nil { return nil, err }
 db.SetMaxOpenConns(1)
 schema := []string{
 `CREATE TABLE IF NOT EXISTS chats (jid TEXT PRIMARY KEY, name TEXT NOT NULL DEFAULT '', last_message TEXT NOT NULL DEFAULT '', last_message_at INTEGER NOT NULL DEFAULT 0, unread INTEGER NOT NULL DEFAULT 0)`,
 `CREATE TABLE IF NOT EXISTS messages (id TEXT NOT NULL, chat_jid TEXT NOT NULL, sender_jid TEXT NOT NULL DEFAULT '', body TEXT NOT NULL DEFAULT '', timestamp INTEGER NOT NULL, from_me INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'received', PRIMARY KEY(chat_jid,id))`,
 `CREATE INDEX IF NOT EXISTS idx_messages_chat_time ON messages(chat_jid,timestamp)`,
 `CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5(chat_jid UNINDEXED, message_id UNINDEXED, body)`,
 }
 for _, q := range schema { if _, err := db.Exec(q); err != nil { db.Close(); return nil, err } }
 return &Store{DB:db}, nil
}

func (s *Store) Close() error { return s.DB.Close() }
func (s *Store) UpsertChat(jid, name string) error {
 _, err := s.DB.Exec(`INSERT INTO chats(jid,name) VALUES(?,?) ON CONFLICT(jid) DO UPDATE SET name=CASE WHEN excluded.name='' THEN chats.name ELSE excluded.name END`, jid,name)
 return err
}
func (s *Store) SaveMessage(m domain.Message) error {
 tx, err := s.DB.Begin()
 if err != nil { return err }
 defer tx.Rollback()
 _, err = tx.Exec(`INSERT INTO messages(id,chat_jid,sender_jid,body,timestamp,from_me,status) VALUES(?,?,?,?,?,?,?) ON CONFLICT(chat_jid,id) DO NOTHING`,m.ID,m.ChatJID,m.SenderJID,m.Body,m.Timestamp.Unix(),m.FromMe,m.Status)
 if err != nil { return err }
 _, err = tx.Exec(`INSERT INTO chats(jid,last_message,last_message_at) VALUES(?,?,?) ON CONFLICT(jid) DO UPDATE SET last_message=excluded.last_message,last_message_at=MAX(chats.last_message_at,excluded.last_message_at)`,m.ChatJID,m.Body,m.Timestamp.Unix())
 if err != nil { return err }
 if m.Body != "" {
  _, err = tx.Exec(`INSERT INTO messages_fts(chat_jid,message_id,body) VALUES(?,?,?)`,m.ChatJID,m.ID,m.Body)
  if err != nil { return err }
 }
 return tx.Commit()
}
func (s *Store) Chats() ([]domain.Chat,error) {
 rows,err:=s.DB.Query(`SELECT jid,name,last_message,last_message_at,unread FROM chats ORDER BY last_message_at DESC,jid`)
 if err!=nil{return nil,err}; defer rows.Close()
 var out []domain.Chat
 for rows.Next(){var c domain.Chat;var ts int64;if err:=rows.Scan(&c.JID,&c.Name,&c.LastMessage,&ts,&c.Unread);err!=nil{return nil,err};c.LastMessageAt=time.Unix(ts,0);out=append(out,c)}
 return out,rows.Err()
}
func (s *Store) Messages(jid string, limit int) ([]domain.Message,error) {
 rows,err:=s.DB.Query(`SELECT id,chat_jid,sender_jid,body,timestamp,from_me,status FROM messages WHERE chat_jid=? ORDER BY timestamp DESC LIMIT ?`,jid,limit)
 if err!=nil{return nil,err};defer rows.Close()
 var out []domain.Message
 for rows.Next(){var m domain.Message;var ts int64;if err:=rows.Scan(&m.ID,&m.ChatJID,&m.SenderJID,&m.Body,&ts,&m.FromMe,&m.Status);err!=nil{return nil,err};m.Timestamp=time.Unix(ts,0);out=append(out,m)}
 for i,j:=0,len(out)-1;i<j;i,j=i+1,j-1{out[i],out[j]=out[j],out[i]}
 return out,rows.Err()
}
func (s *Store) Search(q string, limit int) ([]domain.Message,error) {
 rows,err:=s.DB.Query(`SELECT m.id,m.chat_jid,m.sender_jid,m.body,m.timestamp,m.from_me,m.status FROM messages_fts f JOIN messages m ON m.id=f.message_id AND m.chat_jid=f.chat_jid WHERE messages_fts MATCH ? ORDER BY m.timestamp DESC LIMIT ?`,q,limit)
 if err!=nil{return nil,err};defer rows.Close()
 var out []domain.Message
 for rows.Next(){var m domain.Message;var ts int64;if err:=rows.Scan(&m.ID,&m.ChatJID,&m.SenderJID,&m.Body,&ts,&m.FromMe,&m.Status);err!=nil{return nil,err};m.Timestamp=time.Unix(ts,0);out=append(out,m)}
 return out,rows.Err()
}
