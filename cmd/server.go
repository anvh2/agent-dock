package main

import (
	"context"

	"github.com/anvh2/agent-dock/config"
	"github.com/anvh2/agent-dock/internal/service/execution"
	mcphandler "github.com/anvh2/agent-dock/internal/handler/mcp"
	"github.com/anvh2/agent-dock/internal/service/workspace"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func runServer(ctx context.Context, args []string) error {
	cfg, err := config.Parse(args)
	if err != nil {
		return err
	}
	if cfg.MultiWorkspace {
 server:=mcp.NewServer(&mcp.Implementation{Name:"agent-dock",Version:"0.2.0"},nil)
 return runHTTP(ctx,cfg,server)
 }
 ws, err := workspace.Open(cfg.Workspace)
	if err != nil {
		return err
	}
	defer ws.Close()

	server := mcp.NewServer(&mcp.Implementation{Name: "agent-dock", Version: "0.1.0"}, nil)
	if cfg.Transport == "http" {
		mcphandler.RegisterReadOnly(server, ws)
 mcphandler.RegisterRemoteExecution(server,execution.NewRemote(cfg.Workspace,cfg.GitURL,cfg.GitBranch,cfg.EnableGoTests),cfg.GitURL!="",cfg.EnableGoTests)
		return runHTTP(ctx, cfg, server)
	}
	mcphandler.Register(server, ws, execution.New(cfg.Workspace, cfg.EnableGoTests))
	return server.Run(ctx, &mcp.StdioTransport{})
}
