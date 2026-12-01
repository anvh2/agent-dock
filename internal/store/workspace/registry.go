package workspace

import (
 "database/sql"
 "errors"
 "os"
 "path/filepath"
 "regexp"
 "strings"

 _ "modernc.org/sqlite"
)

type Entry struct {
 ID string `json:"id"`
 Root string `json:"root"`
}

type Registry struct {
 db *sql.DB
}

var validID = regexp.MustCompile("^[a-z][a-z0-9-]{0,62}$")

func Open(path string) (*Registry,error) {
 if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{return nil,err}
 f,err:=os.OpenFile(path,os.O_CREATE|os.O_RDWR,0600)
 if err!=nil{return nil,err}
 if err=f.Close();err!=nil{return nil,err}
 if err=os.Chmod(path,0600);err!=nil{return nil,err}
 db,err:=sql.Open("sqlite",path)
 if err!=nil{return nil,err}
 db.SetMaxOpenConns(1)
 for _,q:=range []string{
  "PRAGMA busy_timeout=5000",
  "CREATE TABLE IF NOT EXISTS workspaces (id TEXT PRIMARY KEY, root TEXT NOT NULL UNIQUE)",
 } {
  if _,err=db.Exec(q);err!=nil{db.Close();return nil,err}
 }
 return &Registry{db:db},nil
}

func (r *Registry) Close() error {return r.db.Close()}

func canonical(path string)(string,error){
 absolute,err:=filepath.Abs(path)
 if err!=nil{return "",err}
 root,err:=filepath.EvalSymlinks(absolute)
 if err!=nil{return "",err}
 info,err:=os.Stat(root)
 if err!=nil{return "",err}
 if !info.IsDir(){return "",errors.New("workspace must be a directory")}
 return root,nil
}

func overlaps(a,b string) bool {
 rel,err:=filepath.Rel(a,b)
 return err==nil && (rel=="." || (rel!=".." && !strings.HasPrefix(rel,".."+string(os.PathSeparator))))
}

func (r *Registry) Add(id,path string) error {
 if !validID.MatchString(id)||path==""{return errors.New("invalid workspace ID or root")}
 root,err:=canonical(path)
 if err!=nil{return err}
 tx,err:=r.db.Begin()
 if err!=nil{return err}
 defer tx.Rollback()
 rows,err:=tx.Query("SELECT root FROM workspaces")
 if err!=nil{return err}
 for rows.Next(){
  var existing string
  if err=rows.Scan(&existing);err!=nil{rows.Close();return err}
  if overlaps(existing,root)||overlaps(root,existing){rows.Close();return errors.New("workspace roots overlap")}
 }
 err=rows.Err()
 rows.Close()
 if err!=nil{return err}
 if _,err=tx.Exec("INSERT INTO workspaces(id,root) VALUES(?,?)",id,root);err!=nil{return err}
 return tx.Commit()
}

func (r *Registry) List() ([]Entry,error){
 rows,err:=r.db.Query("SELECT id,root FROM workspaces ORDER BY id")
 if err!=nil{return nil,err}
 defer rows.Close()
 entries:=make([]Entry,0)
 for rows.Next(){
  var e Entry
  if err=rows.Scan(&e.ID,&e.Root);err!=nil{return nil,err}
  entries=append(entries,e)
 }
 return entries,rows.Err()
}

func (r *Registry) Remove(id string) error {
 result,err:=r.db.Exec("DELETE FROM workspaces WHERE id=?",id)
 if err!=nil{return err}
 n,err:=result.RowsAffected()
 if err!=nil{return err}
 if n!=1{return errors.New("unknown workspace")}
 return nil
}
