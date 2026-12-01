package workspace

import (
 "database/sql"
 "errors"
 "net/url"
 "strings"
)

type ExecutionSettings struct {
 GitURL string
 GitBranch string
 EnableGo bool
}

func (s ExecutionSettings) Validate() error {
 if (s.GitURL=="")!=(s.GitBranch==""){return errors.New("Git URL and branch must be configured together")}
 if s.GitURL==""{return nil}
 u,err:=url.Parse(s.GitURL)
 if err!=nil || u.Scheme!="https" || u.Host!="github.com" || u.User!=nil || u.RawQuery!="" || u.ForceQuery || u.Fragment!="" || !strings.HasSuffix(u.Path,".git") || strings.ContainsAny(u.Path," \t\r\n"){return errors.New("invalid trusted Git URL")}
 b:=s.GitBranch
 if strings.HasPrefix(b,"-") || strings.HasPrefix(b,"/") || strings.HasSuffix(b,"/") || strings.HasSuffix(b,".") || strings.ContainsAny(b," \t\r\n:~^?*[\\") || strings.Contains(b,"..") || strings.Contains(b,"@{") || strings.Contains(b,"//"){return errors.New("invalid Git branch")}
 for _,part:=range strings.Split(b,"/"){if strings.HasPrefix(part,".") || strings.HasSuffix(part,".lock"){return errors.New("invalid Git branch")}}
 return nil
}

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
