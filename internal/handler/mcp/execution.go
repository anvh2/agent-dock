package mcphandler

import (
	"context"
	"log/slog"

	"github.com/anvh2/agent-dock/internal/service/execution"
	"github.com/anvh2/agent-dock/internal/service/policy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ExecuteInput struct {
	Operation policy.Command `json:"operation" jsonschema:"One of git_status, git_diff, go_test, go_build"`
}

func registerExecution(server *mcp.Server, runner *execution.Service) {
	mcp.AddTool(server, &mcp.Tool{Name: "execute_command", Description: "Run a fixed allowed operation. Go build and test require explicit owner opt-in."}, func(ctx context.Context, _ *mcp.CallToolRequest, input ExecuteInput) (*mcp.CallToolResult, execution.Result, error) {
		result, err := runner.Run(ctx, input.Operation)
		slog.Info("command execution", "operation", input.Operation, "exit_code", result.ExitCode, "success", err == nil && result.ExitCode == 0)
		return nil, result, err
	})
}

func RegisterRemoteExecution(server *mcp.Server, runner *execution.Remote, enableGit,enableGo bool) {
 operations:=[]string{"git_status","git_log","git_diff"}
 if enableGit {operations=append(operations,"git_pull")}
 if enableGo {operations=append(operations,"go_build","go_test","go_vet")}
 for _,op:=range operations {
  mcp.AddTool(server,&mcp.Tool{Name:op,Description:"Run the fixed workspace operation "+op},func(ctx context.Context,_ *mcp.CallToolRequest,_ struct{})(*mcp.CallToolResult,execution.Result,error){
   result,err:=runner.Run(ctx,op)
   slog.Info("remote workspace operation","operation",op,"exit_code",result.ExitCode,"success",err==nil && result.ExitCode==0)
   return nil,result,err
  })
 }
}
