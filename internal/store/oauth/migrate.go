package oauth

import (
 "database/sql"
 "github.com/anvh2/agent-dock/db/migrations"
)

func Migrate(db *sql.DB) error {
 return migrations.Apply(db,"oauth",[]migrations.Step{
  {Version:1,SQL:migrations.OAuthV1},
  {Version:2,Upgrade:func(tx *sql.Tx)error{
   if err:=upgradeSessionIDs(tx);err!=nil{return err}
   _,err:=tx.Exec(migrations.OAuthV2);return err
  }},
 })
}

func upgradeSessionIDs(db *sql.Tx) error {
 rows,err:=db.Query("PRAGMA table_info(oauth_sessions)");if err!=nil{return err}
 found:=false
 for rows.Next(){var cid,notnull,pk int;var name,typ string;var defaultValue any;if err=rows.Scan(&cid,&name,&typ,&notnull,&defaultValue,&pk);err!=nil{rows.Close();return err};if name=="session_id"{found=true}}
 err=rows.Err();rows.Close();if err!=nil{return err}
 if !found {if _,err=db.Exec("ALTER TABLE oauth_sessions ADD COLUMN session_id TEXT NOT NULL DEFAULT ''");err!=nil{return err}}
 return nil
}
