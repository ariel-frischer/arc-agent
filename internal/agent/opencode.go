// Package agent contains CLI agent integrations for arc-agent.
package agent

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const (
	DefaultCommand  = "opencode"
	DefaultPreset   = "opencode"
	DefaultModel    = "opencode/minimax-m2.5-free"
	DefaultMaxSteps = 50
)

type OpenCode struct {
	Command string
}

type RunOptions struct {
	Model        string
	WorkDir      string
	Quiet        bool
	MaxSteps     int
	LogPath      string
	AccessPolicy AccessPolicy
	Stdout       io.Writer
	Stderr       io.Writer
}

func NewOpenCode() OpenCode {
	return OpenCode{Command: DefaultCommand}
}

func (o OpenCode) commandName() string {
	if o.Command == "" {
		return DefaultCommand
	}
	return o.Command
}

func (o OpenCode) BuildCommand(ctx context.Context, prompt string, opts RunOptions) *exec.Cmd {
	args := []string{"run"}
	if opts.WorkDir != "" {
		args = append(args, "--dir", opts.WorkDir)
	}
	if model := EffectiveModel(opts.Model); model != "" {
		args = append(args, "-m", model)
	}
	args = append(args, withStepBudget(prompt, opts.MaxSteps))

	cmd := exec.CommandContext(ctx, o.commandName(), args...)
	if opts.WorkDir != "" {
		cmd.Dir = opts.WorkDir
	}
	if content, err := opts.AccessPolicy.OpenCodeConfigContent(); err == nil && content != "" {
		cmd.Env = append(os.Environ(), "OPENCODE_CONFIG_CONTENT="+content)
	}
	if opts.Stdout != nil || opts.Stderr != nil {
		cmd.Stdout = opts.Stdout
		cmd.Stderr = opts.Stderr
		return cmd
	}
	if !opts.Quiet {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	return cmd
}

func (o OpenCode) Validate(ctx context.Context) error {
	if _, err := exec.LookPath(o.commandName()); err != nil {
		return fmt.Errorf("%s not found in PATH", o.commandName())
	}

	cmd := exec.CommandContext(ctx, o.commandName(), "models")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("listing opencode models: %w", err)
	}
	if !strings.Contains(string(out), DefaultModel) {
		return fmt.Errorf("default model %q not found in opencode models", DefaultModel)
	}
	return nil
}

func (o OpenCode) Version(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, o.commandName(), "--version")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("running %s --version: %w", o.commandName(), err)
	}
	return strings.TrimSpace(string(out)), nil
}

func EffectiveModel(model string) string {
	if strings.TrimSpace(model) == "" {
		return DefaultModel
	}
	return strings.TrimSpace(model)
}

func EffectiveCommand(command string) string {
	if strings.TrimSpace(command) == "" {
		return DefaultCommand
	}
	return strings.TrimSpace(command)
}

func EffectiveMaxSteps(maxSteps int) int {
	if maxSteps <= 0 {
		return DefaultMaxSteps
	}
	return maxSteps
}

func withStepBudget(prompt string, maxSteps int) string {
	steps := EffectiveMaxSteps(maxSteps)
	return fmt.Sprintf(`%s

Execution budget:
- Work non-interactively.
- Use at most %d agent steps.
- Return the final answer directly.`, prompt, steps)
}
