package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
 "strings"
 "database/sql"
 "path/filepath"
 "os"
 "encoding/hex"
 _ "modernc.org/sqlite"
 oauthhandler "github.com/anvh2/agent-dock/internal/handler/oauth"
 oauthservice "github.com/anvh2/agent-dock/internal/service/oauth"
 workspaceauth "github.com/anvh2/agent-dock/internal/service/workspaceauth"
 workspacestore "github.com/anvh2/agent-dock/internal/store/workspace"
 mcphandler "github.com/anvh2/agent-dock/internal/handler/mcp"
 "github.com/anvh2/agent-dock/internal/service/execution"
	"time"

	"github.com/anvh2/agent-dock/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func httpHandler(token, host string, next http.Handler) http.Handler {
	return authenticatedHandler(token,host,"",nil,next)
}

func authenticatedHandler(token,host,issuer string, grants *oauthservice.Service,next http.Handler) http.Handler {
 expected := sha256.Sum256([]byte("Bearer " + token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Host != host || r.Header.Get("Origin") != "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		actual := sha256.Sum256([]byte(r.Header.Get("Authorization")))
		bearer,ok:=strings.CutPrefix(r.Header.Get("Authorization"),"Bearer ")
 staticOK:=subtle.ConstantTimeCompare(expected[:], actual[:])==1
 var client,sessionID string
 var oauthOK bool
 if !staticOK && ok && grants!=nil {client,sessionID,oauthOK=grants.AccessIdentity(bearer)}
 if !staticOK && !oauthOK {
			challenge:="Bearer"
 if issuer!="" { challenge+=` resource_metadata="`+issuer+`/.well-known/oauth-protected-resource/mcp"` }
 w.Header().Set("WWW-Authenticate",challenge)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if oauthOK {
 r=r.WithContext(workspaceauth.WithPrincipal(r.Context(),workspacestore.Principal{Issuer:issuer,ClientID:client,SessionID:sessionID}))
 }
 r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
		next.ServeHTTP(w, r)
	})
}

func runHTTP(ctx context.Context, cfg config.Config, server *mcp.Server) error {
	handler := mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{Stateless: true})
	mux := http.NewServeMux()
	var grants *oauthservice.Service
 var oauthDB *sql.DB
 if cfg.PublicURL!="" {
 var err error
 configDir,err:=os.UserConfigDir()
 if err!=nil{return err}
 stateDir:=filepath.Join(configDir,"agent-dock")
 if err=os.MkdirAll(stateDir,0700);err!=nil{return err}
 if err=os.Chmod(stateDir,0700);err!=nil{return err}
 fingerprint:=sha256.Sum256([]byte(cfg.Workspace+"\x00"+cfg.PublicURL))
 dbPath:=filepath.Join(stateDir,"oauth-"+hex.EncodeToString(fingerprint[:12])+".sqlite")
 relative,err:=filepath.Rel(cfg.Workspace,dbPath)
 if err!=nil{return err}
 if relative=="." || (relative!=".." && !strings.HasPrefix(relative,".."+string(os.PathSeparator))) {
  return errors.New("OAuth database must be outside authorized workspace")
 }
 stateFile,err:=os.OpenFile(dbPath,os.O_CREATE|os.O_RDWR,0600)
 if err!=nil{return err}
 if err=stateFile.Close();err!=nil{return err}
 if err=os.Chmod(dbPath,0600);err!=nil{return err}
 oauthDB,err=sql.Open("sqlite",dbPath)
 if err!=nil{return err}
 defer oauthDB.Close()
 oauthDB.SetMaxOpenConns(1)
 for _,statement:=range []string{
  "PRAGMA busy_timeout=5000",
  "PRAGMA journal_mode=WAL",
  "CREATE TABLE IF NOT EXISTS oauth_clients(id TEXT PRIMARY KEY, redirect_uris TEXT NOT NULL)",
  "CREATE TABLE IF NOT EXISTS oauth_sessions(refresh_hash BLOB PRIMARY KEY, client_id TEXT NOT NULL, access_hash BLOB NOT NULL, access_expires_at INTEGER NOT NULL, session_expires_at INTEGER NOT NULL)",
 } { if _,err=oauthDB.Exec(statement);err!=nil{return err} }
 grants,err=oauthservice.NewPersistent(cfg.OwnerSecret,oauthDB)
 if err!=nil { return err }
 registry,err:=oauthservice.NewPersistentRegistry(oauthDB)
 if err!=nil{return err}
 permissions:="Git status, log and diff; no direct file editing"
 if cfg.MultiWorkspace {
  release,e:=lockWorkspaceServer(stateDir)
  if e!=nil{return e};defer release()
  wsRegistry,e:=workspacestore.Open(filepath.Join(stateDir,"workspaces.sqlite"))
  if e!=nil{return e}
  defer wsRegistry.Close()
  if e=wsRegistry.RecoverInterrupted();e!=nil{return e}
  mcphandler.RegisterScopedRead(server,wsRegistry)
  mcphandler.RegisterScopedExecution(server,execution.NewScoped(wsRegistry))
  permissions="Only explicitly owner-bound workspace and session capabilities; no direct file editing"
 }
 if cfg.GitURL!="" {permissions+="; fast-forward Git synchronization from "+cfg.GitURL+" branch "+cfg.GitBranch}
 if cfg.EnableGoTests {permissions+="; Go build, test and vet (trusted code execution)"}
 oauthhandler.New(registry,grants,cfg.PublicURL,cfg.Workspace,permissions).RegisterRoutes(mux)
 }
 var endpoint http.Handler=handler
 if cfg.MultiWorkspace {
  endpoint=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
   if _,err:=workspaceauth.Principal(r.Context());err!=nil{http.Error(w,"OAuth session required",http.StatusForbidden);return}
   handler.ServeHTTP(w,r)
  })
 }
 mux.Handle("/mcp",authenticatedHandler(cfg.Token,cfg.Listen,cfg.PublicURL,grants,endpoint))
	srv := &http.Server{
		Addr: cfg.Listen,
		Handler: http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if r.Host!=cfg.Listen { http.Error(w,"forbidden",http.StatusForbidden);return }
 mux.ServeHTTP(w,r)
 }),
		ReadHeaderTimeout: 5*time.Second,
		ReadTimeout: 15*time.Second,
		IdleTimeout: 60*time.Second,
		MaxHeaderBytes: 16*1024,
	}
	stop := context.AfterFunc(ctx, func() {
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			_ = srv.Close()
		}
	})
	defer stop()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
