package workspace

import "time"

func (r *Registry) BeginAudit(p Principal,id,operation string)(int64,error){
 result,err:=r.db.Exec("INSERT INTO execution_audit(workspace_id,issuer,client_id,operation,started_at,status) VALUES(?,?,?,?,?,?)",id,p.Issuer,p.ClientID,operation,time.Now().UnixNano(),"RUNNING")
 if err!=nil{return 0,err};return result.LastInsertId()
}

func (r *Registry) FinishAudit(id int64,status string,exitCode int) error {
 _,err:=r.db.Exec("UPDATE execution_audit SET finished_at=?,status=?,exit_code=? WHERE id=? AND status='RUNNING'",time.Now().UnixNano(),status,exitCode,id)
 return err
}
