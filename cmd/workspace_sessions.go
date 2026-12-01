package main

import (
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "time"
)

type sessionInfo struct {
 ClientID string `json:"client_id"`
 SessionID string `json:"session_id"`
 ExpiresAt time.Time `json:"expires_at"`
}

func listWorkspaceSessions(args []string) error {
 if len(args)!=2{return errors.New("usage: workspace sessions LEGACY_WORKSPACE ISSUER")}
 dir,err:=os.UserConfigDir()
 if err!=nil{return err}
 fingerprint:=sha256.Sum256([]byte(args[0]+"\x00"+args[1]))
 path:=filepath.Join(dir,"agent-dock","oauth-"+hex.EncodeToString(fingerprint[:12])+".sqlite")
 if _,err=os.Stat(path);err!=nil{return err}
 db,err:=sql.Open("sqlite",path)
 if err!=nil{return err}
 defer db.Close()
 rows,err:=db.Query("SELECT client_id,session_id,session_expires_at FROM oauth_sessions WHERE session_expires_at>? ORDER BY client_id,session_id",time.Now().UnixNano())
 if err!=nil{return err}
 defer rows.Close()
 items:=make([]sessionInfo,0)
 for rows.Next(){
  var item sessionInfo
  var expiry int64
  if err=rows.Scan(&item.ClientID,&item.SessionID,&expiry);err!=nil{return err}
  item.ExpiresAt=time.Unix(0,expiry).UTC()
  items=append(items,item)
 }
 if err=rows.Err();err!=nil{return err}
 return json.NewEncoder(os.Stdout).Encode(items)
}
