package config

import (
	"errors"
	"flag"
	"os"
	"net"
 "net/url"
	"strings"
)

type Config struct {
	Workspace string
	Transport string
	EnableGoTests bool
	Listen string
	Token string
 PublicURL string
 OwnerSecret string
}

func Parse(args []string) (Config, error) {
	var cfg Config
	flags := flag.NewFlagSet("server", flag.ContinueOnError)
	flags.StringVar(&cfg.Workspace, "workspace", "", "Authorized workspace directory")
	flags.StringVar(&cfg.Transport, "transport", "stdio", "MCP transport")
	flags.BoolVar(&cfg.EnableGoTests, "enable-go-tests", false, "Allow trusted repository Go build and tests (arbitrary code execution)")
	flags.StringVar(&cfg.Listen, "listen", "127.0.0.1:8080", "HTTP loopback address")
	cfg.Token = os.Getenv("AGENT_DOCK_TOKEN")
 cfg.PublicURL = os.Getenv("AGENT_DOCK_PUBLIC_URL")
 cfg.OwnerSecret = os.Getenv("AGENT_DOCK_OWNER_SECRET")
	if err := flags.Parse(args); err != nil {
		return cfg, err
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if c.Workspace == "" {
		return errors.New("workspace is required")
	}
	if c.Transport != "stdio" && c.Transport != "http" {
		return errors.New("unsupported transport")
	}
	if c.Transport == "http" {
		host, port, err := net.SplitHostPort(c.Listen)
		if err != nil || port == "" || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
			return errors.New("HTTP requires a loopback IP and port")
		}
		if len(c.Token) < 32 || strings.ContainsAny(c.Token, " \t\r\n") {
			return errors.New("AGENT_DOCK_TOKEN must contain at least 32 non-whitespace characters")
		}
		if c.PublicURL != "" {
 u,err:=url.Parse(c.PublicURL)
 if err!=nil || u.Scheme!="https" || u.Hostname()=="" || u.User!=nil || u.Path!="" || u.RawQuery!="" || u.Fragment!="" || u.ForceQuery { return errors.New("AGENT_DOCK_PUBLIC_URL must be an HTTPS origin without trailing slash") }
 if len(c.OwnerSecret)<32 || c.OwnerSecret==c.Token || strings.ContainsAny(c.OwnerSecret," \t\r\n") { return errors.New("OAuth requires a separate owner secret of at least 32 characters") }
 }
 if c.EnableGoTests {
			return errors.New("HTTP execution is not enabled")
		}
	}
	return nil
}
