package main

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
 "strings"
 oauthhandler "github.com/anvh2/agent-dock/internal/handler/oauth"
 oauthservice "github.com/anvh2/agent-dock/internal/service/oauth"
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
 if subtle.ConstantTimeCompare(expected[:], actual[:]) != 1 && !(ok && grants!=nil && grants.ValidAccess(bearer)) {
			challenge:="Bearer"
 if issuer!="" { challenge+=` resource_metadata="`+issuer+`/.well-known/oauth-protected-resource/mcp"` }
 w.Header().Set("WWW-Authenticate",challenge)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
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
 if cfg.PublicURL!="" {
 var err error
 grants,err=oauthservice.New(cfg.OwnerSecret)
 if err!=nil { return err }
 permissions:="Git status, log and diff; no direct file editing"
 if cfg.GitURL!="" {permissions+="; fast-forward Git synchronization from "+cfg.GitURL+" branch "+cfg.GitBranch}
 if cfg.EnableGoTests {permissions+="; Go build, test and vet (trusted code execution)"}
 oauthhandler.New(oauthservice.NewRegistry(),grants,cfg.PublicURL,cfg.Workspace,permissions).RegisterRoutes(mux)
 }
 mux.Handle("/mcp",authenticatedHandler(cfg.Token,cfg.Listen,cfg.PublicURL,grants,handler))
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
