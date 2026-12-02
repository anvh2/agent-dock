package execution

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"os"
	"path/filepath"
	"time"

	"github.com/anvh2/agent-dock/internal/service/policy"
)

const outputLimit = 256 * 1024

type Result struct {
	ExitCode int    `json:"exit_code"`
	Output string   `json:"output"`
	Truncated bool  `json:"truncated"`
	TimedOut bool   `json:"timed_out"`
}

type Service struct {
	dir string
	goTests bool
}

func New(dir string, enableGoTests ...bool) *Service {
	return &Service{dir: dir, goTests: len(enableGoTests) > 0 && enableGoTests[0]}
}

func (s *Service) Run(ctx context.Context, operation policy.Command) (Result, error) {
	var (
		binary = "git"
		timeout = 15*time.Second
		args []string
		err error
	)
	if operation == "go_test" || operation == "go_build" || operation == "go_vet" {
		if !s.goTests {
			return Result{}, errors.New("Go execution is disabled")
		}
		binary = "go"
		timeout = 120*time.Second
		args = []string{"test", "./..."}
		if operation == "go_vet" { args = []string{"vet","./..."} }
		if operation == "go_build" {
			args = []string{"build", "./..."}
		}
	} else {
		args, err = operation.Arguments()
		if err != nil {
			return Result{}, err
		}
	}
	return s.run(ctx,binary,args,timeout)
}

func (s *Service) run(ctx context.Context,binary string,args []string,timeout time.Duration) (Result,error) {
 ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	executable, err := exec.LookPath(binary)
	if err != nil {
		return Result{}, err
	}
	if !filepath.IsAbs(executable) {
		return Result{}, errors.New("absolute executable required")
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir = s.dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "GIT_CONFIG_COUNT=4", "GIT_CONFIG_KEY_0=core.hooksPath", "GIT_CONFIG_VALUE_0=/dev/null", "GIT_CONFIG_KEY_1=protocol.file.allow", "GIT_CONFIG_VALUE_1=never", "GIT_CONFIG_KEY_2=core.fsmonitor", "GIT_CONFIG_VALUE_2=false", "GIT_CONFIG_KEY_3=core.pager", "GIT_CONFIG_VALUE_3=cat"}
	if binary == "go" {
		cmd.Env = []string{"PATH="+os.Getenv("PATH"), "HOME="+os.Getenv("HOME"), "GOCACHE="+os.Getenv("GOCACHE"), "GOPROXY=off", "GOTOOLCHAIN=local", "GOWORK=off", "GOENV=off"}
	}
	cmd.WaitDelay = time.Second
	output := &limitedOutput{}
	cmd.Stdout = output
	cmd.Stderr = output
	err = cmd.Run()
	result := Result{Output: output.buf.String(), Truncated: output.truncated, TimedOut: errors.Is(ctx.Err(), context.DeadlineExceeded)}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			result.ExitCode = exit.ExitCode()
			return result, nil
		}
		return result, err
	}
	return result, nil
}

type limitedOutput struct {
	buf bytes.Buffer
	truncated bool
}

func (w *limitedOutput) Write(p []byte) (int, error) {
	n := len(p)
	remaining := outputLimit - w.buf.Len()
	if n > remaining {
		p = p[:remaining]
		w.truncated = true
	}
	_, _ = w.buf.Write(p)
	return n, nil
}
