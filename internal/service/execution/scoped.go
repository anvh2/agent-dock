package execution

import (
 "context"
 "errors"
 "hash/fnv"
 "github.com/anvh2/agent-dock/internal/service/workspaceauth"

 registry "github.com/anvh2/agent-dock/internal/store/workspace"
)

type Scoped struct {
 registry *registry.Registry
 locks [64]chan struct{}
}

func NewScoped(r *registry.Registry)*Scoped{
 s:=&Scoped{registry:r}
 for i:=range s.locks{s.locks[i]=make(chan struct{},1)}
 return s
}

func operationCapability(op string)(registry.Capability,error){
 switch op{
 case "git_status","git_log","git_diff":return registry.GitInspect,nil
 case "git_pull":return registry.GitPull,nil
 case "go_build","go_test","go_vet":return registry.GoExecute,nil
 default:return "",errors.New("operation denied")
 }
}

func (s *Scoped) Run(ctx context.Context,p registry.Principal,id,op string)(Result,error){
 capability,err:=operationCapability(op)
 if err!=nil{return Result{},err}
 entry,err:=s.registry.Resolve(p,id,capability)
 if err!=nil{return Result{},registry.ErrForbidden}
 hash:=fnv.New32a()
 _,_=hash.Write([]byte(entry.Root))
 lock:=s.locks[hash.Sum32()%uint32(len(s.locks))]
 select{
 case lock<-struct{}{}:
  defer func(){<-lock}()
 case <-ctx.Done():return Result{},ctx.Err()
 }
 // Recheck authorization after waiting, before starting any process.
 if err=workspaceauth.Revalidate(ctx);err!=nil{return Result{},err}
 current,err:=s.registry.Resolve(p,id,capability)
 if err!=nil || current.Root!=entry.Root{return Result{},registry.ErrForbidden}
 settings,err:=s.registry.ExecutionSettings(id)
 if err!=nil{return Result{},errors.New("workspace execution configuration unavailable")}
 if op=="git_pull" && settings.GitURL==""{return Result{},errors.New("Git synchronization disabled")}
 if capability==registry.GoExecute && !settings.EnableGo{return Result{},errors.New("Go execution disabled")}
 if err=workspaceauth.Revalidate(ctx);err!=nil{return Result{},err}
 auditID,err:=s.registry.BeginAudit(p,id,op)
 if err!=nil{return Result{},errors.New("execution audit unavailable")}
 result,runErr:=NewRemote(current.Root,settings.GitURL,settings.GitBranch,settings.EnableGo).Run(ctx,op)
 status:="SUCCEEDED"
 if runErr!=nil || result.ExitCode!=0 {status="FAILED"}
 if result.TimedOut {status="TIMED_OUT"}
 if err=s.registry.FinishAudit(auditID,status,result.ExitCode);err!=nil{return result,errors.New("operation completed but audit finalization failed")}
 return result,runErr
}
