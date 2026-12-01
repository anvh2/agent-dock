package oauth

import (
 "crypto/subtle"
 "html/template"
 "log"
 "net/http"
 "net/url"
 "strings"

 service "github.com/anvh2/agent-dock/internal/service/oauth"
)

var approvalPage = template.Must(template.New("approval").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Authorize connection · Agent Dock</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#101113;color:#e9e9eb;font:14px system-ui,sans-serif;min-height:100vh;display:grid;place-items:center;padding:24px}main{width:420px;max-width:100%}header{font-size:18px;font-weight:650;margin-bottom:24px}article{background:#18191c;border:1px solid #303136;border-radius:12px;padding:24px}h1{font-size:22px;margin:0 0 8px}p,small{color:#a0a2aa;line-height:1.6}section{border:1px solid #33343a;border-radius:8px;padding:14px;margin:20px 0}h2{font-size:11px;color:#a0a2aa;text-transform:uppercase;margin:0 0 8px}code{overflow-wrap:anywhere}hr{border:0;border-top:1px solid #33343a;margin:14px 0}ul{padding-left:20px;line-height:1.9}input{width:100%;padding:12px;background:#111214;color:white;border:1px solid #555;border-radius:7px;margin:8px 0}nav{display:flex;gap:10px;margin-top:20px}button{flex:1;padding:12px;border:1px solid #555;border-radius:7px;background:transparent;color:white;font:inherit;cursor:pointer}button[value=approve]{background:#eee;color:#111}footer{text-align:center;margin-top:18px;color:#999;font-size:11px}.connection{text-align:center;margin:24px 0;font-weight:600}.muted{color:#999}
</style></head><body><main><header>◈ Agent Dock</header><article><h1>Authorize connection</h1><p>An external MCP client is requesting access to your development workspace.</p><div class="connection">MCP client → Agent Dock</div><section><h2>Authorized workspace · Read only</h2><code>{{.Workspace}}</code><hr><h2>Requested permissions</h2><ul><li>List workspace files</li><li>Read file contents</li><li>Search source code</li><li class="muted">No file modification or command execution</li></ul><hr><h2>Client ID</h2><code>{{.Client}}</code><hr><h2>Client callback (unverified identity)</h2><code>{{.Redirect}}</code></section><form method="post" action="/oauth/authorize"><input type="hidden" name="request_id" value="{{.ID}}"><label for="owner">Owner secret</label><input id="owner" name="owner" type="password" autocomplete="off" required><small>Only the workspace owner can approve this connection.</small><nav><button name="decision" value="deny" formnovalidate>Deny</button><button name="decision" value="approve">Authorize access ↗</button></nav></form></article><footer>OAuth · PKCE S256 · Agent Dock</footer></main></body></html>`))

func approvalHeaders(w http.ResponseWriter) {
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("Referrer-Policy","same-origin")
 w.Header().Set("X-Frame-Options","DENY")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.Header().Set("Content-Security-Policy","default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
}

func (h *Handler) showApproval(w http.ResponseWriter,r *http.Request,req service.Request) {
 id,err:=h.grants.Begin(req,req.RedirectURI)
 if err!=nil { fail(w,400,"invalid_request");return }
 approvalHeaders(w)
 http.SetCookie(w,&http.Cookie{Name:"__Host-dock-approval",Value:id,Path:"/",Secure:true,HttpOnly:true,SameSite:http.SameSiteLaxMode,MaxAge:300})
 w.Header().Set("Content-Type","text/html; charset=utf-8")
 _=approvalPage.Execute(w,struct{ID,Workspace,Client,Redirect string}{id,h.workspace,req.ClientID,req.RedirectURI})
}

func (h *Handler) decide(w http.ResponseWriter,r *http.Request) {
 approvalHeaders(w)
 if r.Header.Get("Origin")!=h.issuer { log.Printf("oauth approval denied: origin mismatch (missing=%t, null=%t)",r.Header.Get("Origin")=="",r.Header.Get("Origin")=="null"); fail(w,403,"access_denied");return }
 r.Body=http.MaxBytesReader(w,r.Body,8192)
 if err:=r.ParseForm();err!=nil { fail(w,400,"invalid_request");return }
 for _,v:=range r.PostForm { if len(v)!=1 { fail(w,400,"invalid_request");return } }
 id:=r.PostForm.Get("request_id")
 cookie,err:=r.Cookie("__Host-dock-approval")
 if err!=nil || id=="" || subtle.ConstantTimeCompare([]byte(id),[]byte(cookie.Value))!=1 { log.Printf("oauth approval denied: browser binding mismatch (cookie missing=%t)",err!=nil); fail(w,403,"access_denied");return }
 var req service.Request
 var code string
 switch r.PostForm.Get("decision") {
 case "approve":
  code,req,err=h.grants.Approve(id,r.PostForm.Get("owner"))
 case "deny":
  req,err=h.grants.Deny(id)
 default:
  fail(w,400,"invalid_request");return
 }
 if err!=nil { log.Print("oauth approval denied: invalid owner secret or expired/consumed request"); fail(w,403,"access_denied");return }
 http.SetCookie(w,&http.Cookie{Name:"__Host-dock-approval",Path:"/",Secure:true,HttpOnly:true,SameSite:http.SameSiteLaxMode,MaxAge:-1})
 target,err:=url.Parse(req.RedirectURI)
 if err!=nil { fail(w,400,"invalid_request");return }
 q:=target.Query()
 for _,key:=range []string{"code","error","error_description","state"} { q.Del(key) }
 if code!="" { q.Set("code",code) } else { q.Set("error","access_denied") }
 if req.State!="" { q.Set("state",req.State) }
 target.RawQuery=q.Encode()
 http.Redirect(w,r,strings.TrimSpace(target.String()),http.StatusSeeOther)
}
