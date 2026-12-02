package workspaceauth

import (
 "context"
 "errors"
 "testing"
 registry "github.com/anvh2/agent-dock/internal/store/workspace"
)

func TestCredentialRevalidation(t *testing.T){
 valid:=true
 ctx:=WithPrincipal(context.Background(),registry.Principal{Issuer:"https://example.com",ClientID:"client",SessionID:"session"})
 ctx=WithValidator(ctx,func()bool{return valid})
 if _,err:=Principal(ctx);err!=nil{t.Fatal(err)}
 valid=false
 if _,err:=Principal(ctx);!errors.Is(err,registry.ErrForbidden){t.Fatalf("expected denied: %v",err)}
 if err:=Revalidate(ctx);!errors.Is(err,registry.ErrForbidden){t.Fatalf("expected denied: %v",err)}
}
