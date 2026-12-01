package oauth

import (
 "errors"
 "net/url"
 "sync"
 "database/sql"
 "encoding/json"
)

type Client struct {
 ID string `json:"client_id"`
 RedirectURIs []string `json:"redirect_uris"`
}

type Registry struct {
 mu sync.RWMutex
 clients map[string]Client
 db *sql.DB
}

func NewRegistry() *Registry {
 return &Registry{clients: make(map[string]Client)}
}

func NewPersistentRegistry(db *sql.DB) (*Registry,error) {
 r:=NewRegistry()
 r.db=db
 rows,err:=db.Query("SELECT id, redirect_uris FROM oauth_clients")
 if err!=nil {return nil,err}
 defer rows.Close()
 for rows.Next() {
  var c Client
  var encoded string
  if err=rows.Scan(&c.ID,&encoded);err!=nil{return nil,err}
  if err=json.Unmarshal([]byte(encoded),&c.RedirectURIs);err!=nil{return nil,err}
  r.clients[c.ID]=c
 }
 return r,rows.Err()
}

func (r *Registry) Register(uris []string) (Client,error) {
 if len(uris)==0 || len(uris)>8 { return Client{},errors.New("invalid redirect URIs") }
 for _,raw := range uris {
  u,err := url.Parse(raw)
  if err != nil || len(raw)>2048 || u.Scheme!="https" || u.Hostname()=="" || u.User!=nil || u.Fragment!="" { return Client{},errors.New("invalid redirect URI") }
 }
 r.mu.Lock()
 defer r.mu.Unlock()
 if len(r.clients)>=128 { return Client{},errors.New("client registry full") }
 c:=Client{ID:randomID(),RedirectURIs:append([]string(nil),uris...)}
 if r.db!=nil {
  data,err:=json.Marshal(c.RedirectURIs)
  if err!=nil {return Client{},err}
  if _,err=r.db.Exec("INSERT INTO oauth_clients(id,redirect_uris) VALUES(?,?)",c.ID,string(data));err!=nil{return Client{},err}
 }
 r.clients[c.ID]=c
 c.RedirectURIs=append([]string(nil),uris...)
 return c,nil
}

func (r *Registry) Allows(id, redirect string) bool {
 r.mu.RLock()
 defer r.mu.RUnlock()
 for _,uri:=range r.clients[id].RedirectURIs { if uri==redirect { return true } }
 return false
}
