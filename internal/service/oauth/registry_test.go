package oauth

import "testing"

func TestRegistry(t *testing.T) {
 r:=NewRegistry()
 if _,err:=r.Register([]string{"http://example.com/callback"});err==nil {t.Fatal("insecure redirect")}
 c,err:=r.Register([]string{"https://example.com/callback"})
 if err!=nil {t.Fatal(err)}
 if !r.Allows(c.ID,"https://example.com/callback") || r.Allows(c.ID,"https://example.com/callback?other=1") || r.Allows("unknown","https://example.com/callback") {t.Fatal("incorrect redirect binding")}
 c.RedirectURIs[0]="https://other.example/callback"
 if r.Allows(c.ID,c.RedirectURIs[0]) {t.Fatal("mutable registry")}
}
