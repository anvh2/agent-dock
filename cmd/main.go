package main

import (
	"context"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "workspace" {
		if err := runWorkspace(os.Args[2:]); err != nil { log.Fatal(err) }
		return
	}
	if len(os.Args) < 2 || os.Args[1] != "server" {
		log.Fatal("usage: agent-dock server --workspace PATH")
	}
	if err := runServer(context.Background(), os.Args[2:]); err != nil {
		log.Fatal(fmt.Errorf("server: %w", err))
	}
}
