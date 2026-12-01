package oauth

import (
 "errors"
 "net/url"
 "sync"
 "database/sql"
 oauthstore "github.com/anvh2/agent-dock/internal/store/oauth"
)

type Client struct {
 ID string `json:"client_id"`
 RedirectURIs []string `json:"redirect_uris"`
}

type Registry struct {
 mu sync.RWMutex
 clients map[string]Client
 store *oauthstore.Store
}

func NewRegistry() *Registry {
 return &Registry{clients: make(map[string]Client)}
}

func NewPersistentRegistry(db *sql.DB) (*Registry,error) {
 r:=NewRegistry()
 if err:=oauthstore.Migrate(db);err!=nil{return nil,err}
 r.store=oauthstore.New(db)
 clients,err:=r.store.Clients();if err!=nil{return nil,err}
 for _,v:=range clients{r.clients[v.ID]=Client{ID:v.ID,RedirectURIs:v.RedirectURIs}}
 return r,nil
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
 if r.store!=nil {
  if err:=r.store.SaveClient(oauthstore.Client{ID:c.ID,RedirectURIs:c.RedirectURIs});err!=nil{return Client{},err}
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
