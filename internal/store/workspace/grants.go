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
 SessionID string
}

func (p Principal) valid() bool {
 u,err:=url.Parse(p.Issuer)
 return err==nil && u.Scheme=="https" && u.Hostname()!="" && u.User==nil && u.Path=="" && u.RawQuery=="" && u.Fragment=="" && !u.ForceQuery && len(p.ClientID)<=256 && strings.TrimSpace(p.ClientID)!="" && len(p.SessionID)<=128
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
 tx,err:=r.db.Begin();if err!=nil{return err};defer tx.Rollback()
 if _,err=tx.Exec("DELETE FROM workspace_session_grants WHERE workspace_id=? AND issuer=? AND client_id=? AND capability=?",id,p.Issuer,p.ClientID,c);err!=nil{return err}
 if _,err=tx.Exec("DELETE FROM workspace_grants WHERE workspace_id=? AND issuer=? AND client_id=? AND capability=?",id,p.Issuer,p.ClientID,c);err!=nil{return err}
 return tx.Commit()
}

// Resolve checks the durable grant before returning a root. The caller must
// derive the principal from authenticated transport state, never tool input.
func (r *Registry) Resolve(p Principal,id string,c Capability)(Entry,error){
 if !p.valid() || !validID.MatchString(id) || !c.valid(){return Entry{},ErrForbidden}
 var e Entry
 query:="SELECT w.id,w.root FROM workspaces w JOIN workspace_grants g ON g.workspace_id=w.id WHERE w.id=? AND g.issuer=? AND g.client_id=? AND g.capability=?"
 args:=[]any{id,p.Issuer,p.ClientID,c}
 if p.SessionID!="" {
  query+=" AND EXISTS (SELECT 1 FROM workspace_session_grants s WHERE s.workspace_id=g.workspace_id AND s.issuer=g.issuer AND s.client_id=g.client_id AND s.capability=g.capability AND s.session_id=?)"
  args=append(args,p.SessionID)
 }
 err:=r.db.QueryRow(query,args...).Scan(&e.ID,&e.Root)
 if errors.Is(err,sql.ErrNoRows){return Entry{},ErrForbidden}
 if err!=nil{return Entry{},err}
 root,err:=canonical(e.Root)
 if err!=nil || root!=e.Root{return Entry{},ErrForbidden}
 return e,nil
}

func (r *Registry) AuthorizedIDs(p Principal)([]string,error){
 if !p.valid(){return nil,ErrForbidden}
 query:="SELECT DISTINCT workspace_id FROM workspace_grants WHERE issuer=? AND client_id=? ORDER BY workspace_id"
 args:=[]any{p.Issuer,p.ClientID}
 if p.SessionID!="" {query="SELECT DISTINCT g.workspace_id FROM workspace_grants g JOIN workspace_session_grants s ON g.workspace_id=s.workspace_id AND g.issuer=s.issuer AND g.client_id=s.client_id AND g.capability=s.capability WHERE g.issuer=? AND g.client_id=? AND s.session_id=? ORDER BY g.workspace_id";args=append(args,p.SessionID)}
 rows,err:=r.db.Query(query,args...)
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

// BindSession explicitly authorizes an existing client capability for one session.
func (r *Registry) BindSession(p Principal,id string,c Capability) error {
 if !p.valid() || p.SessionID=="" || !validID.MatchString(id) || !c.valid(){return ErrForbidden}
 result,err:=r.db.Exec("INSERT INTO workspace_session_grants(workspace_id,issuer,client_id,session_id,capability) SELECT workspace_id,issuer,client_id,?,capability FROM workspace_grants WHERE workspace_id=? AND issuer=? AND client_id=? AND capability=? ON CONFLICT DO NOTHING",p.SessionID,id,p.Issuer,p.ClientID,c)
 if err!=nil{return err};n,err:=result.RowsAffected();if err!=nil{return err};if n==0{var exists int;err=r.db.QueryRow("SELECT 1 FROM workspace_session_grants s JOIN workspace_grants g ON s.workspace_id=g.workspace_id AND s.issuer=g.issuer AND s.client_id=g.client_id AND s.capability=g.capability WHERE s.workspace_id=? AND s.issuer=? AND s.client_id=? AND s.session_id=? AND s.capability=?",id,p.Issuer,p.ClientID,p.SessionID,c).Scan(&exists);if errors.Is(err,sql.ErrNoRows){return ErrForbidden};return err};return nil
}
func (r *Registry) UnbindSession(p Principal,id string,c Capability) error {
 if !p.valid() || p.SessionID=="" || !validID.MatchString(id) || !c.valid(){return ErrForbidden}
 _,err:=r.db.Exec("DELETE FROM workspace_session_grants WHERE workspace_id=? AND issuer=? AND client_id=? AND session_id=? AND capability=?",id,p.Issuer,p.ClientID,p.SessionID,c);return err
}
