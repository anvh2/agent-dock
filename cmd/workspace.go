package main

import (
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "strconv"

 registry "github.com/anvh2/agent-dock/internal/store/workspace"
)

func runWorkspace(args []string) error {
 if len(args)>0 && args[0]=="sessions"{return listWorkspaceSessions(args[1:])}
 if len(args)==0{return errors.New("usage: agent-dock workspace add ID PATH | list | remove ID | grant/revoke ID ISSUER CLIENT_ID CAPABILITY")}
 dir,err:=os.UserConfigDir()
 if err!=nil{return err}
 r,err:=registry.Open(filepath.Join(dir,"agent-dock","workspaces.sqlite"))
 if err!=nil{return err}
 defer r.Close()
 switch args[0] {
 case "add":
  if len(args)!=3{return errors.New("usage: workspace add ID PATH")}
  return r.Add(args[1],args[2])
 case "list":
  if len(args)!=1{return errors.New("usage: workspace list")}
  entries,err:=r.List()
  if err!=nil{return err}
  return json.NewEncoder(os.Stdout).Encode(entries)
 case "grant","revoke":
  if len(args)!=5{return errors.New("usage: workspace grant/revoke ID ISSUER CLIENT_ID CAPABILITY")}
  principal:=registry.Principal{Issuer:args[2],ClientID:args[3]}
  capability:=registry.Capability(args[4])
  if args[0]=="grant"{return r.Grant(principal,args[1],capability)}
  return r.Revoke(principal,args[1],capability)
 case "bind-session","unbind-session":
  if len(args)!=6{return errors.New("usage: workspace bind-session/unbind-session ID ISSUER CLIENT_ID SESSION_ID CAPABILITY")}
  p:=registry.Principal{Issuer:args[2],ClientID:args[3],SessionID:args[4]}
  if args[0]=="bind-session"{return r.BindSession(p,args[1],registry.Capability(args[5]))}
  return r.UnbindSession(p,args[1],registry.Capability(args[5]))
 case "configure-execution":
  if len(args)!=5{return errors.New("usage: workspace configure-execution ID GIT_URL GIT_BRANCH ENABLE_GO")}
  enabled,err:=strconv.ParseBool(args[4])
  if err!=nil{return err}
  return r.ConfigureExecution(args[1],registry.ExecutionSettings{GitURL:args[2],GitBranch:args[3],EnableGo:enabled})
 case "remove":
  if len(args)!=2{return errors.New("usage: workspace remove ID")}
  return r.Remove(args[1])
 default:
  return errors.New("unknown workspace operation")
 }
}
