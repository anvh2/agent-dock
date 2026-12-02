package mcphandler

import (
 "context"
 "errors"

 "github.com/anvh2/agent-dock/internal/service/workspace"
 "github.com/anvh2/agent-dock/internal/service/workspaceauth"
 registry "github.com/anvh2/agent-dock/internal/store/workspace"
 "github.com/modelcontextprotocol/go-sdk/mcp"
)

type WorkspaceInput struct {
 WorkspaceID string `json:"workspace_id"`
}

type ScopedReadInput struct {
 WorkspaceID string `json:"workspace_id"`
 Path string `json:"path"`
}

type ScopedSearchInput struct {
 WorkspaceID string `json:"workspace_id"`
 Query string `json:"query"`
}

type WorkspaceIDs struct {
 IDs []string `json:"workspace_ids"`
}

func openAuthorized(ctx context.Context,r *registry.Registry,id string)(*workspace.Workspace,error){
 p,err:=workspaceauth.Principal(ctx)
 if err!=nil{return nil,err}
 entry,err:=r.Resolve(p,id,registry.Read)
 if err!=nil{return nil,registry.ErrForbidden}
 ws,err:=workspace.Open(entry.Root)
 if err!=nil{return nil,errors.New("workspace unavailable")}
 return ws,nil
}

// RegisterScopedRead is deliberately not wired into the legacy server yet.
// Session-level grants must be enforced before exposing these tools.
func RegisterScopedRead(server *mcp.Server,r *registry.Registry){
 mcp.AddTool(server,&mcp.Tool{Name:"list_workspaces",Description:"List explicitly authorized workspace IDs."},func(ctx context.Context,_ *mcp.CallToolRequest,_ struct{})(*mcp.CallToolResult,WorkspaceIDs,error){
  p,err:=workspaceauth.Principal(ctx)
  if err!=nil{return nil,WorkspaceIDs{},err}
  ids,err:=r.AuthorizedIDs(p)
  if err!=nil{return nil,WorkspaceIDs{},errors.New("workspace discovery unavailable")}
  return nil,WorkspaceIDs{IDs:ids},nil
 })
 mcp.AddTool(server,&mcp.Tool{Name:"workspace_list_files",Description:"List files in an authorized workspace."},func(ctx context.Context,_ *mcp.CallToolRequest,in WorkspaceInput)(*mcp.CallToolResult,workspace.Listing,error){
  ws,err:=openAuthorized(ctx,r,in.WorkspaceID)
  if err!=nil{return nil,workspace.Listing{},err}
  defer ws.Close()
  result,err:=ws.List()
  if err!=nil{return nil,workspace.Listing{},errors.New("workspace listing failed")}
  return nil,result,nil
 })
 mcp.AddTool(server,&mcp.Tool{Name:"workspace_read_file",Description:"Read a workspace-relative file."},func(ctx context.Context,_ *mcp.CallToolRequest,in ScopedReadInput)(*mcp.CallToolResult,ReadOutput,error){
  ws,err:=openAuthorized(ctx,r,in.WorkspaceID)
  if err!=nil{return nil,ReadOutput{},err}
  defer ws.Close()
  content,err:=ws.Read(in.Path)
  if err!=nil{return nil,ReadOutput{},errors.New("workspace read failed")}
  return nil,ReadOutput{Content:content},nil
 })
 mcp.AddTool(server,&mcp.Tool{Name:"workspace_search_code",Description:"Search an authorized workspace."},func(ctx context.Context,_ *mcp.CallToolRequest,in ScopedSearchInput)(*mcp.CallToolResult,workspace.SearchResult,error){
  ws,err:=openAuthorized(ctx,r,in.WorkspaceID)
  if err!=nil{return nil,workspace.SearchResult{},err}
  defer ws.Close()
  result,err:=ws.Search(in.Query)
  if err!=nil{return nil,workspace.SearchResult{},errors.New("workspace search failed")}
  return nil,result,nil
 })
}
