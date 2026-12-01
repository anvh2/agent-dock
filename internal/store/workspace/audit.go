package workspace

import ("time";"errors")

func (r *Registry) BeginAudit(p Principal,id,operation string)(int64,error){
 result,err:=r.db.Exec("INSERT INTO execution_audit(workspace_id,issuer,client_id,operation,started_at,status) VALUES(?,?,?,?,?,?)",id,p.Issuer,p.ClientID,operation,time.Now().UnixNano(),"RUNNING")
 if err!=nil{return 0,err};return result.LastInsertId()
}

func (r *Registry) FinishAudit(id int64,status string,exitCode int) error {
 if status!="SUCCEEDED" && status!="FAILED" && status!="TIMED_OUT"{return errors.New("invalid terminal audit status")}
 result,err:=r.db.Exec("UPDATE execution_audit SET finished_at=?,status=?,exit_code=? WHERE id=? AND status='RUNNING'",time.Now().UnixNano(),status,exitCode,id)
 if err!=nil{return err};n,err:=result.RowsAffected();if err!=nil{return err};if n!=1{return errors.New("audit row not running")};return nil
}

// RecoverInterrupted must only be called while holding the exclusive server lock.
func (r *Registry) RecoverInterrupted() error {
 _,err:=r.db.Exec("UPDATE execution_audit SET status='INTERRUPTED',finished_at=?,exit_code=NULL WHERE status='RUNNING'",time.Now().UnixNano());return err
}
