//go:build darwin || linux

package workspace

import (
 "os"
 "path/filepath"
 "testing"
 "errors"
)

func TestReplacedWorkspaceDenied(t *testing.T){
 dir:=t.TempDir()
 root:=filepath.Join(dir,"repo")
 if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
 r,err:=Open(filepath.Join(dir,"registry.sqlite"));if err!=nil{t.Fatal(err)};defer r.Close()
 if err=r.Add("repo",root);err!=nil{t.Fatal(err)}
 p:=Principal{Issuer:"https://example.com",ClientID:"client",SessionID:"session"}
 if err=r.Grant(p,"repo",Read);err!=nil{t.Fatal(err)}
 if err=r.BindSession(p,"repo",Read);err!=nil{t.Fatal(err)}
 if _,err=r.Resolve(p,"repo",Read);err!=nil{t.Fatal(err)}
 if err=os.Rename(root,root+"-old");err!=nil{t.Fatal(err)}
 if err=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
 if _,err=r.Resolve(p,"repo",Read);!errors.Is(err,ErrForbidden){t.Fatalf("replacement must be denied: %v",err)}
}
