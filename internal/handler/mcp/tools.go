package mcphandler

import (
	"context"
	"github.com/anvh2/agent-dock/internal/service/workspace"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ReadInput struct {
	Path string `json:"path" jsonschema:"Workspace-relative file path"`
}

type ReadOutput struct {
	Content string `json:"content"`
}

func Register(server *mcp.Server, ws *workspace.Workspace) {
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
