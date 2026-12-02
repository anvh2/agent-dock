package workspace

import (
 "path/filepath"
 "testing"
)

func TestAuditRecovery(t *testing.T){
 path:=filepath.Join(t.TempDir(),"registry.sqlite")
 r,err:=Open(path);if err!=nil{t.Fatal(err)}
 p:=Principal{Issuer:"https://example.com",ClientID:"client",SessionID:"session"}
 a,err:=r.BeginAudit(p,"repo","go_test");if err!=nil{t.Fatal(err)}
 b,err:=r.BeginAudit(p,"repo","git_status");if err!=nil{t.Fatal(err)}
 if err=r.FinishAudit(b,"SUCCEEDED",0);err!=nil{t.Fatal(err)}
 if err=r.Close();err!=nil{t.Fatal(err)}
 r,err=Open(path);if err!=nil{t.Fatal(err)};defer r.Close()
 if err=r.RecoverInterrupted();err!=nil{t.Fatal(err)}
 var status string
 if err=r.db.QueryRow("SELECT status FROM execution_audit WHERE id=?",a).Scan(&status);err!=nil||status!="INTERRUPTED"{t.Fatal(status,err)}
 if err=r.db.QueryRow("SELECT status FROM execution_audit WHERE id=?",b).Scan(&status);err!=nil||status!="SUCCEEDED"{t.Fatal(status,err)}
 if err=r.FinishAudit(a,"SUCCEEDED",0);err==nil{t.Fatal("interrupted audit overwritten")}
}
