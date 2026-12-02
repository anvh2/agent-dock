//go:build darwin || linux

package workspace

import (
 "errors"
 "fmt"
 "os"
 "syscall"
)

func directoryIdentity(path string)(string,error){
 info,err:=os.Lstat(path)
 if err!=nil{return "",err}
 if !info.IsDir(){return "",errors.New("workspace directory required")}
 stat,ok:=info.Sys().(*syscall.Stat_t)
 if !ok{return "",errors.New("filesystem identity unavailable")}
 return fmt.Sprintf("%d:%d",stat.Dev,stat.Ino),nil
}
