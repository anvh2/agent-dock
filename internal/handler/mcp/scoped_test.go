package mcphandler

import (
 "context"
 "errors"
 "os"
 "path/filepath"
 "testing"

 "github.com/anvh2/agent-dock/internal/service/workspaceauth"
 registry "github.com/anvh2/agent-dock/internal/store/workspace"
)

func TestScopedReadAuthorization(t *testing.T){
 dir:=t.TempDir()
 root:=filepath.Join(dir,"repo")
 if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
 r,err:=registry.Open(filepath.Join(dir,"registry.sqlite"))
 if err!=nil{t.Fatal(err)}
 defer r.Close()
 if err=r.Add("repo",root);err!=nil{t.Fatal(err)}
 p:=registry.Principal{Issuer:"https://example.com",ClientID:"client",SessionID:"session-a"}
 ctx:=workspaceauth.WithPrincipal(context.Background(),p)
 if _,err=openAuthorized(ctx,r,"repo");!errors.Is(err,registry.ErrForbidden){t.Fatal(err)}
 if err=r.Grant(p,"repo",registry.Read);err!=nil{t.Fatal(err)}
 if _,err=openAuthorized(ctx,r,"repo");!errors.Is(err,registry.ErrForbidden){t.Fatal(err)}
 if err=r.BindSession(p,"repo",registry.Read);err!=nil{t.Fatal(err)}
 if _,err=openAuthorized(context.Background(),r,"repo");!errors.Is(err,registry.ErrForbidden){t.Fatal(err)}
 ws,err:=openAuthorized(ctx,r,"repo")
 if err!=nil{t.Fatal(err)}
 ws.Close()
 if err=r.Revoke(p,"repo",registry.Read);err!=nil{t.Fatal(err)}
 if _,err=openAuthorized(ctx,r,"repo");!errors.Is(err,registry.ErrForbidden){t.Fatal(err)}
}
