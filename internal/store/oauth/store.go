package oauth

import (
 "database/sql"
 "encoding/json"
 "errors"
 "time"
)

type Session struct {
 RefreshHash, AccessHash [32]byte
 ClientID, ID string
 AccessExpiry, Expires time.Time
}

type Client struct {
 ID string `json:"client_id"`
 RedirectURIs []string `json:"redirect_uris"`
}

type Store struct { db *sql.DB }

func New(db *sql.DB)*Store{return &Store{db:db}}

func (s *Store) Sessions(now time.Time)([]Session,error){
 if _,err:=s.db.Exec("DELETE FROM oauth_sessions WHERE session_expires_at <= ?",now.UnixNano());err!=nil{return nil,err}
 rows,err:=s.db.Query("SELECT refresh_hash,client_id,access_hash,access_expires_at,session_expires_at,session_id FROM oauth_sessions WHERE session_expires_at > ?",now.UnixNano())
 if err!=nil{return nil,err};defer rows.Close()
 var result []Session
 for rows.Next(){
  var v Session
  var refresh,access []byte
  var a,e int64
  if err=rows.Scan(&refresh,&v.ClientID,&access,&a,&e,&v.ID);err!=nil{return nil,err}
  if len(refresh)!=32||len(access)!=32||v.ID==""{return nil,errors.New("invalid persisted session")}
  copy(v.RefreshHash[:],refresh);copy(v.AccessHash[:],access)
  v.AccessExpiry=time.Unix(0,a);v.Expires=time.Unix(0,e)
  result=append(result,v)
 }
 return result,rows.Err()
}

const insertSession="INSERT INTO oauth_sessions(refresh_hash,client_id,access_hash,access_expires_at,session_expires_at,session_id) VALUES(?,?,?,?,?,?)"

func sessionArgs(v Session)[]any{return []any{v.RefreshHash[:],v.ClientID,v.AccessHash[:],v.AccessExpiry.UnixNano(),v.Expires.UnixNano(),v.ID}}

func(s *Store) Save(v Session)error{
 _,err:=s.db.Exec(insertSession,sessionArgs(v)...);return err
}

func(s *Store) Delete(key [32]byte)error{
 _,err:=s.db.Exec("DELETE FROM oauth_sessions WHERE refresh_hash=?",key[:]);return err
}

var ErrRotationConflict=errors.New("session rotation conflict")

func(s *Store) Rotate(old [32]byte,v Session)error{
 tx,err:=s.db.Begin();if err!=nil{return err};defer tx.Rollback()
 result,err:=tx.Exec("DELETE FROM oauth_sessions WHERE refresh_hash=? AND client_id=? AND session_id=?",old[:],v.ClientID,v.ID)
 if err!=nil{return err}
 n,err:=result.RowsAffected();if err!=nil{return err};if n!=1{return ErrRotationConflict}
 if _,err=tx.Exec(insertSession,sessionArgs(v)...);err!=nil{return err}
 return tx.Commit()
}

func(s *Store) Clients()([]Client,error){
 rows,err:=s.db.Query("SELECT id,redirect_uris FROM oauth_clients");if err!=nil{return nil,err};defer rows.Close()
 var result []Client
 for rows.Next(){var c Client;var encoded string;if err=rows.Scan(&c.ID,&encoded);err!=nil{return nil,err};if err=json.Unmarshal([]byte(encoded),&c.RedirectURIs);err!=nil{return nil,err};result=append(result,c)}
 return result,rows.Err()
}

func(s *Store) SaveClient(c Client)error{
 data,err:=json.Marshal(c.RedirectURIs);if err!=nil{return err}
 _,err=s.db.Exec("INSERT INTO oauth_clients(id,redirect_uris) VALUES(?,?)",c.ID,string(data));return err
}
