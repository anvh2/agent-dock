package migrations

import (
 "database/sql"
 "fmt"
)

type Step struct {
 Version int
 SQL string
 Upgrade func(*sql.Tx) error
}

// Apply serializes migration writers using a write transaction before reading
// the current version. Schema and version changes commit together.
func Apply(db *sql.DB, namespace string, steps []Step) error {
 tx,err:=db.Begin()
 if err!=nil{return err}
 defer tx.Rollback()
 if _,err=tx.Exec("CREATE TABLE IF NOT EXISTS schema_migrations(namespace TEXT PRIMARY KEY, version INTEGER NOT NULL)");err!=nil{return err}
 if _,err=tx.Exec("INSERT INTO schema_migrations(namespace,version) VALUES(?,0) ON CONFLICT DO NOTHING",namespace);err!=nil{return err}
 var version int
 if err=tx.QueryRow("SELECT version FROM schema_migrations WHERE namespace=?",namespace).Scan(&version);err!=nil{return err}
 if version<0 || version>len(steps){return fmt.Errorf("unsupported %s schema version %d",namespace,version)}
 for i,step:=range steps {
  if step.Version!=i+1{return fmt.Errorf("invalid migration sequence")}
  if step.Version<=version{continue}
  if step.SQL!=""{if _,err=tx.Exec(step.SQL);err!=nil{return fmt.Errorf("migration %s/%d: %w",namespace,step.Version,err)}}
  if step.Upgrade!=nil{if err=step.Upgrade(tx);err!=nil{return err}}
  if _,err=tx.Exec("UPDATE schema_migrations SET version=? WHERE namespace=?",step.Version,namespace);err!=nil{return err}
 }
 return tx.Commit()
}
