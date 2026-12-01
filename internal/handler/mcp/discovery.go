package mcphandler

import (
	"context"
	"log/slog"

	"github.com/anvh2/agent-dock/internal/service/workspace"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SearchInput struct {
	Query string `json:"query"`
}

type CreateInput struct {
	Path string `json:"path"`
	Content string `json:"content"`
}

func registerDiscovery(server *mcp.Server, ws *workspace.Workspace, writable bool) {
	mcp.AddTool(server, &mcp.Tool{Name: "list_files", Description: "List regular workspace files."}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, workspace.Listing, error) {
		result, err := ws.List()
		slog.Info("workspace list", "success", err == nil)
		return nil, result, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "search_code", Description: "Search workspace files for literal text."}, func(_ context.Context, _ *mcp.CallToolRequest, input SearchInput) (*mcp.CallToolResult, workspace.SearchResult, error) {
		result, err := ws.Search(input.Query)
		slog.Info("workspace search", "success", err == nil)
		return nil, result, err
	})
	if writable {
		registerCreate(server, ws)
	}
}

func registerCreate(server *mcp.Server, ws *workspace.Workspace) {
	mcp.AddTool(server, &mcp.Tool{Name: "create_file", Description: "Create a new file without overwriting existing files."}, func(_ context.Context, _ *mcp.CallToolRequest, input CreateInput) (*mcp.CallToolResult, ReplaceOutput, error) {
		err := ws.Create(input.Path, input.Content)
		slog.Info("workspace create", "success", err == nil)
		return nil, ReplaceOutput{Applied: err == nil}, err
	})
}
