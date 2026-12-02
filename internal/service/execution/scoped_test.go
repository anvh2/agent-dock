package execution

import (
 "context"
 "os"
 "path/filepath"
 "testing"

 registry "github.com/anvh2/agent-dock/internal/store/workspace"
)

func TestScopedExecutionDeniedByDefault(t *testing.T){
 dir:=t.TempDir()
 root:=filepath.Join(dir,"repo")
 if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
 r,err:=registry.Open(filepath.Join(dir,"registry.sqlite"))
 if err!=nil{t.Fatal(err)}
 defer r.Close()
 if err=r.Add("repo",root);err!=nil{t.Fatal(err)}
 p:=registry.Principal{Issuer:"https://example.com",ClientID:"client"}
 runner:=NewScoped(r)
 for _,op:=range []string{"git_status","git_pull","go_test","shell"}{
  if _,err=runner.Run(context.Background(),p,"repo",op);err==nil{t.Fatal("unexpected permission",op)}
 }
 if err=r.Grant(p,"repo",registry.GoExecute);err!=nil{t.Fatal(err)}
 if _,err=runner.Run(context.Background(),p,"repo","go_test");err==nil{t.Fatal("execution enabled without configuration")}
 if err=r.Grant(p,"repo",registry.GitPull);err!=nil{t.Fatal(err)}
 if _,err=runner.Run(context.Background(),p,"repo","git_pull");err==nil{t.Fatal("pull enabled without configuration")}
}
