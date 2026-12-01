package oauth

import (
 "crypto/sha256"
 "encoding/base64"
 "path/filepath"
 "strings"
 "testing"

 "database/sql"
 _ "modernc.org/sqlite"
)

func TestPersistentOAuthRestart(t *testing.T) {
 dbPath:=filepath.Join(t.TempDir(),"oauth.sqlite")
 db,err:=sql.Open("sqlite",dbPath)
 if err!=nil{t.Fatal(err)}
 for _,statement:=range []string{
  "CREATE TABLE oauth_clients(id TEXT PRIMARY KEY,redirect_uris TEXT NOT NULL)",
  "CREATE TABLE oauth_sessions(refresh_hash BLOB PRIMARY KEY,client_id TEXT NOT NULL,access_hash BLOB NOT NULL,access_expires_at INTEGER NOT NULL,session_expires_at INTEGER NOT NULL)",
 } {
  if _,err=db.Exec(statement);err!=nil{t.Fatal(err)}
 }
 owner:=strings.Repeat("s",64)
 registry,err:=NewPersistentRegistry(db)
 if err!=nil{t.Fatal(err)}
 client,err:=registry.Register([]string{"https://chatgpt.com/connector/oauth/test"})
 if err!=nil{t.Fatal(err)}
 svc,err:=NewPersistent(owner,db)
 if err!=nil{t.Fatal(err)}
 verifier:=strings.Repeat("v",43)
 sum:=sha256.Sum256([]byte(verifier))
 req:=Request{ClientID:client.ID,RedirectURI:client.RedirectURIs[0],Challenge:base64.RawURLEncoding.EncodeToString(sum[:])}
 id,err:=svc.Begin(req,req.RedirectURI)
 if err!=nil{t.Fatal(err)}
 code,_,err:=svc.Approve(id,owner)
 if err!=nil{t.Fatal(err)}
 first,err:=svc.Exchange(code,req.ClientID,req.RedirectURI,verifier)
 if err!=nil{t.Fatal(err)}
 if err=db.Close();err!=nil{t.Fatal(err)}
 db,err=sql.Open("sqlite",dbPath)
 if err!=nil{t.Fatal(err)}
 defer db.Close()
 registry2,err:=NewPersistentRegistry(db)
 if err!=nil || !registry2.Allows(client.ID,req.RedirectURI){t.Fatal("client not restored",err)}
 svc2,err:=NewPersistent(owner,db)
 if err!=nil || !svc2.ValidAccess(first.AccessToken){t.Fatal("access not restored",err)}
 second,err:=svc2.Refresh(client.ID,first.RefreshToken)
 if err!=nil{t.Fatal(err)}
 svc3,err:=NewPersistent(owner,db)
 if err!=nil || svc3.ValidAccess(first.AccessToken) || !svc3.ValidAccess(second.AccessToken){t.Fatal("rotation not durable",err)}
 if _,err=svc3.Refresh(client.ID,first.RefreshToken);err==nil{t.Fatal("refresh replay after restart")}
 if err=svc3.Revoke(client.ID,second.RefreshToken);err!=nil{t.Fatal(err)}
 svc4,err:=NewPersistent(owner,db)
 if err!=nil || svc4.ValidAccess(second.AccessToken){t.Fatal("revoke not durable",err)}
}
