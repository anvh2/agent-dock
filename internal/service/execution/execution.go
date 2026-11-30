package execution

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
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
}

func New(dir string) *Service {
	return &Service{dir: dir}
}

func (s *Service) Run(ctx context.Context, operation policy.Command) (Result, error) {
	args, err := operation.Arguments()
	if err != nil {
		return Result{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = s.dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0"}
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
