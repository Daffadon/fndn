package infra

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type CommandRunner interface {
	Run(ctx context.Context, name string, args []string, dir string) error
}
type runner struct{}

func NewCommandRunner() CommandRunner {
	return &runner{}
}

func (r *runner) Run(ctx context.Context, name string, args []string, dir string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(errBuf.String())
		if detail == "" {
			return fmt.Errorf("%s %s failed in %q: %w", name, strings.Join(args, " "), dir, err)
		}
		return fmt.Errorf("%s %s failed in %q: %w\n%s", name, strings.Join(args, " "), dir, err, detail)
	}
	return nil
}
