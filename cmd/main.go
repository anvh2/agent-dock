package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/anvh2/agent-dock/internal/dock"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	root := flag.String("workspace", "", "Authorized workspace directory")
	flag.Parse()
	workspace, err := dock.Open(*root)
	if err != nil {
		log.Fatal(err)
	}
	defer workspace.Close()

	server := mcp.NewServer(&mcp.Implementation{Name: "agent-dock", Version: "0.1.0"}, nil)
	dock.Register(server, workspace)
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
