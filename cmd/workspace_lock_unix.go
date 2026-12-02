//go:build darwin || linux

package main

import (
 "errors"
 "os"
 "path/filepath"
 "syscall"
)

func lockWorkspaceServer(dir string)(func(),error){
 f,err:=os.OpenFile(filepath.Join(dir,"workspace-server.lock"),os.O_CREATE|os.O_RDWR,0600)
 if err!=nil{return nil,err}
 if err=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);err!=nil{f.Close();return nil,errors.New("another multi-workspace server is running")}
 return func(){_ = syscall.Flock(int(f.Fd()),syscall.LOCK_UN);_ = f.Close()},nil
}
