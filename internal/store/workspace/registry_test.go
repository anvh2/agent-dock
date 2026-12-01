package workspace

import (
 "os"
 "path/filepath"
 "testing"
)

func TestRegistryPersistence(t *testing.T){
 dir:=t.TempDir()
 path:=filepath.Join(dir,"registry.sqlite")
 root:=filepath.Join(dir,"repo")
 if err:=os.MkdirAll(filepath.Join(root,"child"),0700);err!=nil{t.Fatal(err)}
 r,err:=Open(path)
 if err!=nil{t.Fatal(err)}
 if err=r.Add("repo",root);err!=nil{t.Fatal(err)}
 if err=r.Add("child",filepath.Join(root,"child"));err==nil{t.Fatal("overlap accepted")}
 if err=r.Close();err!=nil{t.Fatal(err)}
 r,err=Open(path)
 if err!=nil{t.Fatal(err)}
 defer r.Close()
 entries,err:=r.List()
 if err!=nil||len(entries)!=1||entries[0].ID!="repo"{t.Fatal(entries,err)}
 if err=r.Remove("repo");err!=nil{t.Fatal(err)}
 entries,err=r.List()
 if err!=nil||len(entries)!=0{t.Fatal(entries,err)}
}
