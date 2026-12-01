package oauth

import (
 "encoding/json"
 "net/http"
 "net/url"
 "strings"

 service "github.com/anvh2/agent-dock/internal/service/oauth"
)

type Handler struct {
 registry *service.Registry
 grants *service.Service
 issuer string
 workspace string
 permissions string
}

func New(registry *service.Registry, grants *service.Service, issuer string, workspace ...string) *Handler {
 h:= &Handler{registry:registry,grants:grants,issuer:strings.TrimRight(issuer,"/")}
 if len(workspace)>0 { h.workspace=workspace[0] }
 if len(workspace)>1 {h.permissions=workspace[1]}
 return h
}

// RegisterRoutes installs discovery, registration and authorization-request handlers.
// Approval and token issuance are intentionally not exposed until integrated.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
 mux.HandleFunc("GET /.well-known/oauth-protected-resource",h.resource)
 mux.HandleFunc("GET /.well-known/oauth-protected-resource/mcp",h.resource)
 mux.HandleFunc("GET /.well-known/oauth-authorization-server",h.metadata)
 mux.HandleFunc("POST /oauth/register",h.register)
 mux.HandleFunc("GET /oauth/authorize",h.authorize)
 mux.HandleFunc("POST /oauth/authorize",h.decide)
 mux.HandleFunc("POST /oauth/token",h.token)
 mux.HandleFunc("POST /oauth/revoke",h.revoke)
}

func reply(w http.ResponseWriter,status int,value any) {
 w.Header().Set("Content-Type","application/json")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.WriteHeader(status)
 _=json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter,status int,code string) {
 reply(w,status,map[string]string{"error":code})
}

func (h *Handler) resource(w http.ResponseWriter,r *http.Request) {
 reply(w,200,map[string]any{"resource":h.issuer+"/mcp","authorization_servers":[]string{h.issuer}})
}

func (h *Handler) metadata(w http.ResponseWriter,r *http.Request) {
 reply(w,200,map[string]any{"issuer":h.issuer,"authorization_endpoint":h.issuer+"/oauth/authorize","token_endpoint":h.issuer+"/oauth/token","registration_endpoint":h.issuer+"/oauth/register","revocation_endpoint":h.issuer+"/oauth/revoke","response_types_supported":[]string{"code"},"grant_types_supported":[]string{"authorization_code","refresh_token"},"token_endpoint_auth_methods_supported":[]string{"none"},"revocation_endpoint_auth_methods_supported":[]string{"none"},"code_challenge_methods_supported":[]string{"S256"}})
}

func (h *Handler) register(w http.ResponseWriter,r *http.Request) {
 r.Body=http.MaxBytesReader(w,r.Body,16384)
 var input struct {
  RedirectURIs []string `json:"redirect_uris"`
  TokenAuth string `json:"token_endpoint_auth_method"`
  GrantTypes []string `json:"grant_types"`
  ResponseTypes []string `json:"response_types"`
 }
 if err:=json.NewDecoder(r.Body).Decode(&input); err!=nil || input.TokenAuth!="none" { fail(w,400,"invalid_client_metadata");return }
 for _,g:=range input.GrantTypes { if g!="authorization_code" && g!="refresh_token" { fail(w,400,"invalid_client_metadata");return } }
 for _,v:=range input.ResponseTypes { if v!="code" { fail(w,400,"invalid_client_metadata");return } }
 c,err:=h.registry.Register(input.RedirectURIs)
 if err!=nil { fail(w,400,"invalid_redirect_uri");return }
 reply(w,201,map[string]any{"client_id":c.ID,"redirect_uris":c.RedirectURIs,"token_endpoint_auth_method":"none","grant_types":[]string{"authorization_code","refresh_token"},"response_types":[]string{"code"}})
}

func (h *Handler) authorize(w http.ResponseWriter,r *http.Request) {
 q,err:=url.ParseQuery(r.URL.RawQuery)
 if err!=nil { fail(w,400,"invalid_request");return }
 for _,v:=range q { if len(v)!=1 { fail(w,400,"invalid_request");return } }
 req:=service.Request{ClientID:q.Get("client_id"),RedirectURI:q.Get("redirect_uri"),Challenge:q.Get("code_challenge"),State:q.Get("state")}
 if q.Get("response_type")!="code" || q.Get("code_challenge_method")!="S256" || !h.registry.Allows(req.ClientID,req.RedirectURI) || (q.Get("resource")!="" && q.Get("resource")!=h.issuer+"/mcp") { fail(w,400,"invalid_request");return }
 if len(req.State)>2048 || h.workspace=="" { fail(w,400,"invalid_request");return }
 h.showApproval(w,r,req)
}
