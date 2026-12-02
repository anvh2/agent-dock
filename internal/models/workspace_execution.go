package models

import (
 "errors"
 "net/url"
 "strings"
)

type Workspace struct {
 ID string `json:"id"`
 Root string `json:"root"`
}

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

