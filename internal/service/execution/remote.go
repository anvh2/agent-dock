package execution

import (
 "context"
 "errors"
 "strings"
 "path/filepath"
 "sync"
 "time"
 "github.com/anvh2/agent-dock/internal/service/policy"
)

// Remote serializes synchronization and execution for a trusted workspace.
type Remote struct {
 mu sync.Mutex
 runner *Service
 url,branch string
}

func NewRemote(dir,url,branch string,enableGo bool) *Remote {
 return &Remote{runner:New(dir,enableGo),url:url,branch:branch}
}

func (s *Remote) Run(ctx context.Context,operation string) (Result,error) {
 s.mu.Lock()
 defer s.mu.Unlock()
 if strings.HasPrefix(operation,"git_") {
  top,err:=s.runner.run(ctx,"git",[]string{"rev-parse","--show-toplevel"},15*time.Second)
  if err!=nil || top.ExitCode!=0 || top.TimedOut || top.Truncated {return Result{},errors.New("Git repository root required")}
  actual,err:=filepath.EvalSymlinks(strings.TrimSpace(top.Output))
  if err!=nil{return Result{},errors.New("Git repository root unavailable")}
  expected,err:=filepath.EvalSymlinks(s.runner.dir)
  if err!=nil || actual!=expected{return Result{},errors.New("workspace must be the Git repository root")}
 }
 if operation!="git_pull" {
  switch operation {
  case "git_status","git_log","git_diff","go_build","go_test","go_vet":
   return s.runner.Run(ctx,policy.Command(operation))
  default: return Result{},errors.New("operation denied")
  }
 }
 if s.url=="" || s.branch=="" { return Result{},errors.New("Git synchronization disabled") }
 git:=func(args ...string)(Result,error){return s.runner.run(ctx,"git",args,120*time.Second)}
 branch,err:=git("symbolic-ref","--short","HEAD")
 if err!=nil || branch.ExitCode!=0 || strings.TrimSpace(branch.Output)!=s.branch {return Result{},errors.New("workspace must be on configured branch")}
 status,err:=git("status","--porcelain","--untracked-files=all")
 if err!=nil || status.ExitCode!=0 || status.Output!="" || status.Truncated {return Result{},errors.New("workspace must be clean; no automatic stash or reset")}
 fetched,err:=git("-c","protocol.allow=never","-c","protocol.https.allow=always","fetch","--no-tags","--no-recurse-submodules",s.url,"refs/heads/"+s.branch)
 if err!=nil || fetched.ExitCode!=0 || fetched.TimedOut {return fetched,err}
 ancestor,err:=git("merge-base","--is-ancestor","HEAD","FETCH_HEAD")
 if err!=nil || ancestor.ExitCode!=0 {return Result{},errors.New("remote is not a fast-forward of local HEAD")}
 status,err=git("status","--porcelain","--untracked-files=all")
 if err!=nil || status.ExitCode!=0 || status.TimedOut || status.Truncated || status.Output!="" {return Result{},errors.New("workspace changed during fetch")}
 branch,err=git("symbolic-ref","--short","HEAD")
 if err!=nil || branch.ExitCode!=0 || branch.TimedOut || strings.TrimSpace(branch.Output)!=s.branch {return Result{},errors.New("branch changed during fetch")}
 return git("merge","--ff-only","--no-edit","FETCH_HEAD")
}
