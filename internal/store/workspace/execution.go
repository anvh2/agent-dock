package workspace

import (
 "database/sql"
 "errors"
 "github.com/anvh2/agent-dock/internal/models"
)

type ExecutionSettings = models.ExecutionSettings

func (r *Registry) ConfigureExecution(id string,s ExecutionSettings) error {
 if !validID.MatchString(id){return ErrForbidden}
 if err:=s.Validate();err!=nil{return err}
 _,err:=r.db.Exec("INSERT INTO workspace_execution(workspace_id,git_url,git_branch,enable_go) VALUES(?,?,?,?) ON CONFLICT(workspace_id) DO UPDATE SET git_url=excluded.git_url,git_branch=excluded.git_branch,enable_go=excluded.enable_go",id,s.GitURL,s.GitBranch,s.EnableGo)
 return err
}

func (r *Registry) ExecutionSettings(id string)(ExecutionSettings,error){
 var s ExecutionSettings
 err:=r.db.QueryRow("SELECT git_url,git_branch,enable_go FROM workspace_execution WHERE workspace_id=?",id).Scan(&s.GitURL,&s.GitBranch,&s.EnableGo)
 if errors.Is(err,sql.ErrNoRows){return s,nil}
 if err!=nil{return s,err}
 return s,s.Validate()
}
