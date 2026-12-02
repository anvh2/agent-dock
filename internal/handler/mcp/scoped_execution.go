package mcphandler

import (
 "context"
 "errors"

 "github.com/anvh2/agent-dock/internal/service/execution"
 "github.com/anvh2/agent-dock/internal/service/workspaceauth"
 "github.com/modelcontextprotocol/go-sdk/mcp"
)

// RegisterScopedExecution is not enabled in the legacy HTTP server.
func RegisterScopedExecution(server *mcp.Server,runner *execution.Scoped){
 for _,op:=range []string{"git_status","git_log","git_diff","git_pull","go_build","go_test","go_vet"}{
  mcp.AddTool(server,&mcp.Tool{Name:"workspace_"+op,Description:"Run the authorized fixed operation "+op},func(ctx context.Context,_ *mcp.CallToolRequest,in WorkspaceInput)(*mcp.CallToolResult,execution.Result,error){
   p,err:=workspaceauth.Principal(ctx)
   if err!=nil{return nil,execution.Result{},err}
   result,err:=runner.Run(ctx,p,in.WorkspaceID,op)
   if err!=nil{return nil,result,errors.New("workspace operation denied or failed")}
   return nil,result,nil
  })
 }
}
