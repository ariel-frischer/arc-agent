// Package agent contains CLI agent integrations for arc-agent.
package agent

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type OpenCode struct {
	Command string
}

func NewOpenCode() OpenCode {
	return OpenCode{Command: DefaultCommand}
}

func (o OpenCode) Name() Name {
	return NameOpenCode
}

func (o OpenCode) DefaultCommand() string {
	return DefaultCommand
}

func (o OpenCode) commandName(opts RunOptions) string {
	if opts.Command != "" {
		return strings.TrimSpace(opts.Command)
	}
	if o.Command != "" {
		return strings.TrimSpace(o.Command)
	}
	return o.DefaultCommand()
}

func (o OpenCode) BuildCommand(ctx context.Context, prompt string, opts RunOptions) (*exec.Cmd, error) {
	workDir, err := normalizedWorkDir(opts.WorkDir)
	if err != nil {
		return nil, err
	}
	args := []string{"run"}
	if workDir != "" {
		args = append(args, "--dir", workDir)
	}
	if model := EffectiveModel(opts.Model); model != "" {
		args = append(args, "-m", model)
	}
	policy := workspaceSandboxPolicy(opts.AccessPolicy, workDir, opts.ContextScope)
	if policy.Profile == PermissionProfileFull && agentUsesCallerContext(workDir, opts.ContextScope) {
		args = append(args, "--dangerously-skip-permissions")
	}
	args = append(args, withStepBudget(prompt, opts.MaxSteps))

	cmd := exec.CommandContext(ctx, o.commandName(opts), args...)
	if workDir != "" {
		cmd.Dir = workDir
	}
	applyContextScopeEnv(cmd, workDir, opts.ContextScope)
	if policy.Profile != "" && !agentUsesCallerContext(workDir, opts.ContextScope) {
		if content, err := policy.OpenCodeConfigContent(); err == nil && content != "" {
			cmd.Env = setEnvValue(cmd.Env, "OPENCODE_CONFIG_CONTENT", content)
		} else if err != nil {
			return nil, err
		}
	}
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

func (o OpenCode) Validate(ctx context.Context, cfg RuntimeConfig) error {
	command := EffectiveProviderCommand(o, firstNonEmpty(cfg.Command, o.Command))
	if err := commandPath(command); err != nil {
		return err
	}

	cmd := exec.CommandContext(ctx, command, "models")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("listing opencode models: %w", err)
	}
	if !strings.Contains(string(out), DefaultModel) {
		return fmt.Errorf("default model %q not found in opencode models", DefaultModel)
	}
	return nil
}

func (o OpenCode) Version(ctx context.Context, cfg RuntimeConfig) (string, error) {
	command := EffectiveProviderCommand(o, firstNonEmpty(cfg.Command, o.Command))
	cmd := exec.CommandContext(ctx, command, "--version")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("running %s --version: %w", command, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
