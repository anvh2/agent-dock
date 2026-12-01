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
