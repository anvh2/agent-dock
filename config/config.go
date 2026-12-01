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
 GitURL string
 GitBranch string
 MultiWorkspace bool
}

func Parse(args []string) (Config, error) {
	var cfg Config
	flags := flag.NewFlagSet("server", flag.ContinueOnError)
	flags.StringVar(&cfg.Workspace, "workspace", "", "Authorized workspace directory")
	flags.StringVar(&cfg.Transport, "transport", "stdio", "MCP transport")
	flags.BoolVar(&cfg.EnableGoTests, "enable-go-tests", false, "Allow trusted repository Go build and tests (arbitrary code execution)")
	flags.StringVar(&cfg.Listen, "listen", "127.0.0.1:8080", "HTTP loopback address")
	flags.StringVar(&cfg.GitURL,"git-url","","Trusted HTTPS GitHub repository URL for synchronization")
 flags.StringVar(&cfg.GitBranch,"git-branch","","Trusted branch for synchronization")
 flags.BoolVar(&cfg.MultiWorkspace,"multi-workspace",false,"Enable OAuth-only scoped workspace tools")
 cfg.Token = os.Getenv("AGENT_DOCK_TOKEN")
 cfg.PublicURL = os.Getenv("AGENT_DOCK_PUBLIC_URL")
 cfg.OwnerSecret = os.Getenv("AGENT_DOCK_OWNER_SECRET")
	if err := flags.Parse(args); err != nil {
		return cfg, err
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if c.MultiWorkspace && (c.Transport!="http" || c.PublicURL=="" || c.EnableGoTests || c.GitURL!="" || c.GitBranch!="") {return errors.New("multi-workspace requires OAuth HTTP and per-workspace execution settings")}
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
 if (c.GitURL=="") != (c.GitBranch=="") { return errors.New("git-url and git-branch must be configured together") }
 if c.GitURL!="" {
  u,err:=url.Parse(c.GitURL)
  if err!=nil || u.Scheme!="https" || u.Host!="github.com" || u.User!=nil || u.RawQuery!="" || u.Fragment!="" || !strings.HasSuffix(u.Path,".git") || strings.ContainsAny(u.Path," \t\r\n") { return errors.New("trusted Git URL must be an HTTPS github.com repository ending in .git") }
  if strings.HasPrefix(c.GitBranch,"-") || strings.ContainsAny(c.GitBranch," \t\r\n:~^?*[\\") || strings.Contains(c.GitBranch,"..") { return errors.New("invalid Git branch") }
 }
 if (c.EnableGoTests || c.GitURL!="") && c.PublicURL=="" { return errors.New("remote execution requires OAuth configuration") }
	}
	return nil
}
