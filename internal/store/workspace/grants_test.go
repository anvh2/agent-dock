package workspace

import (
 "errors"
 "os"
 "path/filepath"
 "testing"
)

func TestGrantIsolation(t *testing.T){
 dir:=t.TempDir()
 root:=filepath.Join(dir,"repo")
 if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
 r,err:=Open(filepath.Join(dir,"registry.sqlite"))
 if err!=nil{t.Fatal(err)}
 defer r.Close()
 if err=r.Add("repo",root);err!=nil{t.Fatal(err)}
 p:=Principal{Issuer:"https://example.com",ClientID:"client-a"}
 other:=Principal{Issuer:p.Issuer,ClientID:"client-b"}
 denied:=func(p Principal,c Capability){
  t.Helper()
  if _,err:=r.Resolve(p,"repo",c);!errors.Is(err,ErrForbidden){t.Fatal("expected denial",err)}
 }
 denied(p,Read)
 if err=r.Grant(p,"repo",Read);err!=nil{t.Fatal(err)}
 if _,err=r.Resolve(p,"repo",Read);err!=nil{t.Fatal(err)}
 denied(other,Read)
 denied(p,GoExecute)
 denied(Principal{Issuer:"https://other.example",ClientID:p.ClientID},Read)
 ids,err:=r.AuthorizedIDs(p)
 if err!=nil||len(ids)!=1||ids[0]!="repo"{t.Fatal(ids,err)}
 if err=r.Revoke(p,"repo",Read);err!=nil{t.Fatal(err)}
 denied(p,Read)
 if err=r.Grant(p,"repo",Read);err!=nil{t.Fatal(err)}
 if err=r.Remove("repo");err!=nil{t.Fatal(err)}
 if err=r.Add("repo",root);err!=nil{t.Fatal(err)}
 denied(p,Read)
}
