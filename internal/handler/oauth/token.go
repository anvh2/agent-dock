package oauth

import (
 "net/http"
 service "github.com/anvh2/agent-dock/internal/service/oauth"
)

func tokenForm(w http.ResponseWriter,r *http.Request) bool {
 r.Body=http.MaxBytesReader(w,r.Body,16384)
 if err:=r.ParseForm();err!=nil { fail(w,400,"invalid_request");return false }
 for _,v:=range r.PostForm { if len(v)!=1 { fail(w,400,"invalid_request");return false } }
 return true
}

func (h *Handler) token(w http.ResponseWriter,r *http.Request) {
 if !tokenForm(w,r) { return }
 f:=r.PostForm
 if f.Get("resource")!="" && f.Get("resource")!=h.issuer+"/mcp" { fail(w,400,"invalid_target");return }
 var tokens service.Tokens
 var err error
 switch f.Get("grant_type") {
 case "authorization_code":
  if !h.registry.Allows(f.Get("client_id"),f.Get("redirect_uri")) { fail(w,400,"invalid_grant");return }
  tokens,err=h.grants.Exchange(f.Get("code"),f.Get("client_id"),f.Get("redirect_uri"),f.Get("code_verifier"))
 case "refresh_token":
  tokens,err=h.grants.Refresh(f.Get("client_id"),f.Get("refresh_token"))
 default:
  fail(w,400,"unsupported_grant_type");return
 }
 if err!=nil { fail(w,400,"invalid_grant");return }
 w.Header().Set("Pragma","no-cache")
 reply(w,200,tokens)
}

func (h *Handler) revoke(w http.ResponseWriter,r *http.Request) {
 if !tokenForm(w,r) { return }
 if err:=h.grants.Revoke(r.PostForm.Get("client_id"),r.PostForm.Get("token"));err!=nil {fail(w,500,"server_error");return}
 reply(w,200,map[string]string{})
}
