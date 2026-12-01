package workspace

import (
 "database/sql"
 "errors"
 "net/url"
 "strings"
)

type Capability string

const (
 Read Capability = "READ"
 GitInspect Capability = "GIT_INSPECT"
 GitPull Capability = "GIT_PULL"
 GoExecute Capability = "GO_EXECUTE"
)

type Principal struct {
 Issuer string
 ClientID string
}

func (p Principal) valid() bool {
 u,err:=url.Parse(p.Issuer)
 return err==nil && u.Scheme=="https" && u.Hostname()!="" && u.User==nil && u.Path=="" && u.RawQuery=="" && u.Fragment=="" && !u.ForceQuery && len(p.ClientID)<=256 && strings.TrimSpace(p.ClientID)!=""
}

func (c Capability) valid() bool {
 return c==Read || c==GitInspect || c==GitPull || c==GoExecute
}

var ErrForbidden = errors.New("workspace access denied")

// Grant is called only by the local owner management interface.
func (r *Registry) Grant(p Principal,id string,c Capability) error {
 if !p.valid() || !validID.MatchString(id) || !c.valid(){return ErrForbidden}
 _,err:=r.db.Exec("INSERT INTO workspace_grants(workspace_id,issuer,client_id,capability) VALUES(?,?,?,?) ON CONFLICT DO NOTHING",id,p.Issuer,p.ClientID,c)
 return err
}

func (r *Registry) Revoke(p Principal,id string,c Capability) error {
 if !p.valid() || !validID.MatchString(id) || !c.valid(){return ErrForbidden}
 _,err:=r.db.Exec("DELETE FROM workspace_grants WHERE workspace_id=? AND issuer=? AND client_id=? AND capability=?",id,p.Issuer,p.ClientID,c)
 return err
}

// Resolve checks the durable grant before returning a root. The caller must
// derive the principal from authenticated transport state, never tool input.
func (r *Registry) Resolve(p Principal,id string,c Capability)(Entry,error){
 if !p.valid() || !validID.MatchString(id) || !c.valid(){return Entry{},ErrForbidden}
 var e Entry
 err:=r.db.QueryRow("SELECT w.id,w.root FROM workspaces w JOIN workspace_grants g ON g.workspace_id=w.id WHERE w.id=? AND g.issuer=? AND g.client_id=? AND g.capability=?",id,p.Issuer,p.ClientID,c).Scan(&e.ID,&e.Root)
 if errors.Is(err,sql.ErrNoRows){return Entry{},ErrForbidden}
 if err!=nil{return Entry{},err}
 root,err:=canonical(e.Root)
 if err!=nil || root!=e.Root{return Entry{},ErrForbidden}
 return e,nil
}

func (r *Registry) AuthorizedIDs(p Principal)([]string,error){
 if !p.valid(){return nil,ErrForbidden}
 rows,err:=r.db.Query("SELECT DISTINCT workspace_id FROM workspace_grants WHERE issuer=? AND client_id=? ORDER BY workspace_id",p.Issuer,p.ClientID)
 if err!=nil{return nil,err}
 defer rows.Close()
 ids:=make([]string,0)
 for rows.Next(){
  var id string
  if err=rows.Scan(&id);err!=nil{return nil,err}
  ids=append(ids,id)
 }
 return ids,rows.Err()
}
