package workspace

import (
 "database/sql"
 "errors"
 "os"
 "net/url"
 "path/filepath"
 "regexp"
 "strings"

 _ "modernc.org/sqlite"
 "github.com/anvh2/agent-dock/db/migrations"
 "github.com/anvh2/agent-dock/internal/models"
)

type Entry = models.Workspace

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
 db,err:=sql.Open("sqlite",(&url.URL{Scheme:"file",Path:path,RawQuery:"_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"}).String())
 if err!=nil{return nil,err}
 db.SetMaxOpenConns(1)
 if err=migrations.Apply(db,"workspace",[]migrations.Step{{Version:1,SQL:migrations.WorkspaceV1},{Version:2,SQL:migrations.WorkspaceV2}});err!=nil{db.Close();return nil,err}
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
 identity,err:=directoryIdentity(root)
 if err!=nil{return err}
 configDir,err:=os.UserConfigDir()
 if err!=nil{return err}
 stateDir,err:=filepath.Abs(filepath.Join(configDir,"agent-dock"))
 if err!=nil{return err}
 if resolved,e:=filepath.EvalSymlinks(stateDir);e==nil{stateDir=resolved}else if !os.IsNotExist(e){return e}
 if overlaps(root,stateDir)||overlaps(stateDir,root){return errors.New("workspace overlaps private gateway state")}
 tx,err:=r.db.Begin()
 if err!=nil{return err}
 defer tx.Rollback()
 rows,err:=tx.Query("SELECT root FROM workspaces")
 if err!=nil{return err}
 for rows.Next(){
  var existing string
  if err=rows.Scan(&existing);err!=nil{rows.Close();return err}
  existingInfo,statErr:=os.Stat(existing)
  rootInfo,rootErr:=os.Stat(root)
  if statErr!=nil || rootErr!=nil {rows.Close();return errors.New("registered workspace unavailable; remove stale registration first")}
  if os.SameFile(existingInfo,rootInfo)||overlaps(existing,root)||overlaps(root,existing){rows.Close();return errors.New("workspace roots overlap")}
 }
 err=rows.Err()
 rows.Close()
 if err!=nil{return err}
 if _,err=tx.Exec("INSERT INTO workspaces(id,root,root_identity) VALUES(?,?,?)",id,root,identity);err!=nil{return err}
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
