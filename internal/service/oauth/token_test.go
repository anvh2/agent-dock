package oauth

import (
 "crypto/sha256"
 "encoding/base64"
 "strings"
 "testing"
)

func TestTokenLifecycle(t *testing.T) {
 owner:=strings.Repeat("a",64)
 s,err:=New(owner)
 if err!=nil {t.Fatal(err)}
 verifier:=strings.Repeat("b",43)
 digest:=sha256.Sum256([]byte(verifier))
 req:=Request{ClientID:"client",RedirectURI:"https://example.com/callback",Challenge:base64.RawURLEncoding.EncodeToString(digest[:])}
 id,err:=s.Begin(req,req.RedirectURI)
 if err!=nil {t.Fatal(err)}
 code,_,err:=s.Approve(id,owner)
 if err!=nil {t.Fatal(err)}
 first,err:=s.Exchange(code,req.ClientID,req.RedirectURI,verifier)
 if err!=nil || !s.ValidAccess(first.AccessToken) {t.Fatal("exchange failed",err)}
 if _,err=s.Exchange(code,req.ClientID,req.RedirectURI,verifier);err==nil {t.Fatal("code replay")}
 if _,err=s.Refresh("other",first.RefreshToken);err==nil {t.Fatal("wrong client")}
 second,err:=s.Refresh(req.ClientID,first.RefreshToken)
 if err!=nil || s.ValidAccess(first.AccessToken) || !s.ValidAccess(second.AccessToken) {t.Fatal("rotation failed",err)}
 if _,err=s.Refresh(req.ClientID,first.RefreshToken);err==nil {t.Fatal("refresh replay")}
 s.Revoke(req.ClientID,second.RefreshToken)
 if s.ValidAccess(second.AccessToken) {t.Fatal("revocation failed")}
}
