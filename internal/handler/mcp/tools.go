package mcphandler

import (
	"context"
	"log/slog"

	"github.com/anvh2/agent-dock/internal/service/workspace"
	"github.com/anvh2/agent-dock/internal/service/execution"
	"github.com/anvh2/agent-dock/internal/service/policy"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ReadInput struct {
	Path string `json:"path" jsonschema:"Workspace-relative file path"`
}

type ReadOutput struct {
	Content string `json:"content"`
}

func RegisterReadOnly(server *mcp.Server, ws *workspace.Workspace) {
	registerDiscovery(server, ws, false)
	tool := &mcp.Tool{
		Name: "read_file",
		Description: "Read a regular file within the authorized workspace.",
	}
	mcp.AddTool(server, tool, func(_ context.Context, _ *mcp.CallToolRequest, input ReadInput) (*mcp.CallToolResult, ReadOutput, error) {
		content, err := ws.Read(input.Path)
		slog.Info("workspace read", "success", err == nil)
		return nil, ReadOutput{Content: content}, err
	})
}

func Register(server *mcp.Server, ws *workspace.Workspace, runner *execution.Service) {
	RegisterReadOnly(server, ws)
	registerCreate(server, ws)
	registerExecution(server, runner)
	for _, operation := range []policy.Command{policy.CommandGitStatus, policy.CommandGitDiff} {
		mcp.AddTool(server, &mcp.Tool{Name: string(operation), Description: "Inspect the trusted local Git workspace."}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, execution.Result, error) {
			result, err := runner.Run(ctx, operation)
			slog.Info("command execution", "operation", operation, "exit_code", result.ExitCode, "success", err == nil && result.ExitCode == 0)
			return nil, result, err
		})
	}
	mcp.AddTool(server, &mcp.Tool{Name: "replace_text", Description: "Replace exactly one matching text span in an existing workspace file."}, func(_ context.Context, _ *mcp.CallToolRequest, input ReplaceInput) (*mcp.CallToolResult, ReplaceOutput, error) {
		err := ws.Replace(input.Path, input.Old, input.New)
		slog.Info("workspace edit", "success", err == nil)
		return nil, ReplaceOutput{Applied: err == nil}, err
	})
}

type ReplaceInput struct {
	Path string `json:"path"`
	Old string `json:"old"`
	New string `json:"new"`
}

type ReplaceOutput struct {
	Applied bool `json:"applied"`
}
