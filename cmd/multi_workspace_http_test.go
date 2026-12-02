package main

import (
 "crypto/sha256"
 "encoding/base64"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"

 mcphandler "github.com/anvh2/agent-dock/internal/handler/mcp"
 oauth "github.com/anvh2/agent-dock/internal/service/oauth"
 registry "github.com/anvh2/agent-dock/internal/store/workspace"
 "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestScopedMCPHTTP(t *testing.T) {
 dir:=t.TempDir()
 root:=filepath.Join(dir,"repo")
 if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(filepath.Join(root,"hello.txt"),[]byte("scoped-test-marker"),0600);err!=nil{t.Fatal(err)}
 store,err:=registry.Open(filepath.Join(dir,"registry.sqlite"))
 if err!=nil{t.Fatal(err)}
 defer store.Close()
 if err=store.Add("repo",root);err!=nil{t.Fatal(err)}
 owner:=strings.Repeat("a",64)
 service,err:=oauth.New(owner)
 if err!=nil{t.Fatal(err)}
 issue:=func() oauth.Tokens {
  t.Helper()
  verifier:=strings.Repeat("b",43)
  digest:=sha256.Sum256([]byte(verifier))
  req:=oauth.Request{ClientID:"client",RedirectURI:"https://example.com/callback",Challenge:base64.RawURLEncoding.EncodeToString(digest[:])}
  id,e:=service.Begin(req,req.RedirectURI);if e!=nil{t.Fatal(e)}
  code,_,e:=service.Approve(id,owner);if e!=nil{t.Fatal(e)}
  tokens,e:=service.Exchange(code,req.ClientID,req.RedirectURI,verifier);if e!=nil{t.Fatal(e)}
  return tokens
 }
 first,second:=issue(),issue()
 client,session,ok:=service.AccessIdentity(first.AccessToken)
 if !ok||session==""{t.Fatal("missing identity")}
 principal:=registry.Principal{Issuer:"https://example.com",ClientID:client,SessionID:session}
 if err=store.Grant(principal,"repo",registry.Read);err!=nil{t.Fatal(err)}
 if err=store.BindSession(principal,"repo",registry.Read);err!=nil{t.Fatal(err)}
 server:=mcp.NewServer(&mcp.Implementation{Name:"test",Version:"1"},nil)
 mcphandler.RegisterScopedRead(server,store)
 transport:=mcp.NewStreamableHTTPHandler(func(_ *http.Request)*mcp.Server{return server},&mcp.StreamableHTTPOptions{Stateless:true})
 handler:=authenticatedHandler("static-token","127.0.0.1:8080",principal.Issuer,service,transport)
 call:=func(token,id string)string{
  t.Helper()
  body:=`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"workspace_read_file","arguments":{"workspace_id":"`+id+`","path":"hello.txt"}}}`
  req:=httptest.NewRequest("POST","http://127.0.0.1:8080/mcp",strings.NewReader(body))
  req.Header.Set("Authorization","Bearer "+token)
  req.Header.Set("Content-Type","application/json")
  req.Header.Set("Accept","application/json, text/event-stream")
  req.Header.Set("MCP-Protocol-Version","2025-03-26")
  rec:=httptest.NewRecorder()
  handler.ServeHTTP(rec,req)
  if rec.Code!=200{t.Fatalf("unexpected HTTP status %d: %s",rec.Code,rec.Body.String())}
  return rec.Body.String()
 }
 allowed:=func(token string){t.Helper();if body:=call(token,"repo");!strings.Contains(body,"scoped-test-marker"){t.Fatal(body)}}
 denied:=func(token,id string){t.Helper();body:=call(token,id);if strings.Contains(body,"scoped-test-marker")||!strings.Contains(body,"workspace access denied"){t.Fatal(body)}}
 allowed(first.AccessToken)
 denied(second.AccessToken,"repo")
 denied("static-token","repo")
 denied(first.AccessToken,"unknown")
 rotated,err:=service.Refresh(client,first.RefreshToken);if err!=nil{t.Fatal(err)}
 allowed(rotated.AccessToken)
 if err=store.Revoke(principal,"repo",registry.Read);err!=nil{t.Fatal(err)}
 denied(rotated.AccessToken,"repo")
}
