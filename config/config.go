package config

import (
	"errors"
	"flag"
)

type Config struct {
	Workspace string
	Transport string
	EnableGoTests bool
}

func Parse(args []string) (Config, error) {
	var cfg Config
	flags := flag.NewFlagSet("server", flag.ContinueOnError)
	flags.StringVar(&cfg.Workspace, "workspace", "", "Authorized workspace directory")
	flags.StringVar(&cfg.Transport, "transport", "stdio", "MCP transport")
	flags.BoolVar(&cfg.EnableGoTests, "enable-go-tests", false, "Allow trusted repository Go build and tests (arbitrary code execution)")
	if err := flags.Parse(args); err != nil {
		return cfg, err
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if c.Workspace == "" {
		return errors.New("workspace is required")
	}
	if c.Transport != "stdio" {
		return errors.New("only stdio transport is enabled")
	}
	return nil
}
