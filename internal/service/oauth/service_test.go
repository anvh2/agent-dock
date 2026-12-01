package oauth

import (
 "crypto/sha256"
 "encoding/base64"
 "strings"
 "testing"
)

func TestApprovalAndPKCE(t *testing.T) {
 owner := strings.Repeat("a",64)
 s,err := New(owner)
 if err != nil { t.Fatal(err) }
 verifier := strings.Repeat("b",43)
 digest := sha256.Sum256([]byte(verifier))
 req := Request{ClientID:"client", RedirectURI:"https://example.com/callback", Challenge:base64.RawURLEncoding.EncodeToString(digest[:])}
 if _,err := s.Begin(req,"https://other.example/callback"); err == nil { t.Fatal("unregistered redirect accepted") }
 id,err := s.Begin(req,req.RedirectURI)
 if err != nil { t.Fatal(err) }
 if err := s.Redeem(id,req.ClientID,req.RedirectURI,verifier); err == nil { t.Fatal("pending request redeemed") }
 if _,_,err := s.Approve(id,"wrong"); err == nil { t.Fatal("unauthorized approval") }
 code,approved,err := s.Approve(id,owner)
 if err != nil || approved != req { t.Fatal("approval failed",err) }
 if retry,again,err:=s.Approve(id,owner);err!=nil || retry!=code || again!=req {t.Fatal("approval retry not idempotent",err)}
 if err := s.Redeem(code,"other",req.RedirectURI,verifier); err == nil { t.Fatal("wrong client") }
 if err := s.Redeem(code,req.ClientID,req.RedirectURI,strings.Repeat("c",43)); err == nil { t.Fatal("wrong verifier") }
 if err := s.Redeem(code,req.ClientID,req.RedirectURI,verifier); err != nil { t.Fatal(err) }
 if err := s.Redeem(code,req.ClientID,req.RedirectURI,verifier); err == nil { t.Fatal("code replay") }
 if _,_,err:=s.Approve(id,owner);err==nil{t.Fatal("redeemed approval replay")}
}
