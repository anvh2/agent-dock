package main

import (
 "encoding/json"
 "errors"
 "os"
 "path/filepath"

 registry "github.com/anvh2/agent-dock/internal/store/workspace"
)

func runWorkspace(args []string) error {
 if len(args)==0{return errors.New("usage: agent-dock workspace add ID PATH | list | remove ID")}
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
 case "remove":
  if len(args)!=2{return errors.New("usage: workspace remove ID")}
  return r.Remove(args[1])
 default:
  return errors.New("unknown workspace operation")
 }
}
