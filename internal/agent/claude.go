package agent

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Claude struct {
	Command string
}

func (c Claude) Name() Name {
	return NameClaude
}

func (c Claude) DefaultCommand() string {
	return "claude"
}

func (c Claude) commandName(opts RunOptions) string {
	if opts.Command != "" {
		return strings.TrimSpace(opts.Command)
	}
	if c.Command != "" {
		return strings.TrimSpace(c.Command)
	}
	return c.DefaultCommand()
}

func (c Claude) BuildCommand(ctx context.Context, prompt string, opts RunOptions) (*exec.Cmd, error) {
	workDir, err := normalizedWorkDir(opts.WorkDir)
	if err != nil {
		return nil, err
	}
	args := []string{"-p", withStepBudget(prompt, opts.MaxSteps)}
	if model := EffectiveModel(opts.Model); model != "" {
		args = append(args, "--model", model)
	}
	args = append(args, "--output-format", "stream-json", "--verbose")
	if effectivePolicy(opts.AccessPolicy).Profile == PermissionProfileFull {
		args = append(args, "--dangerously-skip-permissions")
	}

	cmd := exec.CommandContext(ctx, c.commandName(opts), args...)
	if workDir != "" {
		cmd.Dir = workDir
	}
	applyContextScopeEnv(cmd, workDir, opts.ContextScope)
	if opts.Stdout != nil || opts.Stderr != nil {
		cmd.Stdout = opts.Stdout
		cmd.Stderr = opts.Stderr
		return cmd, nil
	}
	if !opts.Quiet {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	return cmd, nil
}

func (c Claude) Validate(ctx context.Context, cfg RuntimeConfig) error {
	command := EffectiveProviderCommand(c, firstNonEmpty(cfg.Command, c.Command))
	if err := commandPath(command); err != nil {
		return err
	}
	if _, err := c.Version(ctx, RuntimeConfig{Command: command}); err != nil {
		return err
	}
	return nil
}

func (c Claude) Version(ctx context.Context, cfg RuntimeConfig) (string, error) {
	command := EffectiveProviderCommand(c, firstNonEmpty(cfg.Command, c.Command))
	cmd := exec.CommandContext(ctx, command, "--version")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("running %s --version: %w", command, err)
	}
	return strings.TrimSpace(string(out)), nil
}
