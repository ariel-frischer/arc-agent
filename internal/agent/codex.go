package agent

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Codex struct {
	Command string
}

func (c Codex) Name() Name {
	return NameCodex
}

func (c Codex) DefaultCommand() string {
	return "codex"
}

func (c Codex) commandName(opts RunOptions) string {
	if opts.Command != "" {
		return strings.TrimSpace(opts.Command)
	}
	if c.Command != "" {
		return strings.TrimSpace(c.Command)
	}
	return c.DefaultCommand()
}

func (c Codex) BuildCommand(ctx context.Context, prompt string, opts RunOptions) (*exec.Cmd, error) {
	workDir, err := normalizedWorkDir(opts.WorkDir)
	if err != nil {
		return nil, err
	}
	args := []string{"exec"}
	if workDir != "" {
		args = append(args, "-C", workDir)
	}
	if model := EffectiveModel(opts.Model); model != "" {
		args = append(args, "-m", model)
	}

	policy := workspaceSandboxPolicy(opts.AccessPolicy, workDir, opts.ContextScope)
	if policy.Profile == PermissionProfileFull && agentUsesCallerContext(workDir, opts.ContextScope) {
		args = append(args, "--dangerously-bypass-approvals-and-sandbox")
	} else {
		args = append(args, "--sandbox", codexSandbox(policy))
	}
	if !agentUsesCallerContext(workDir, opts.ContextScope) {
		args = append(args, "-c", "approval_policy=\"never\"")
		if policy.Web == PermissionAllow {
			args = append(args, "-c", "sandbox_workspace_write.network_access=true")
		}
		args = append(args, "--skip-git-repo-check", "--ephemeral")
	}
	if opts.CodexOutput.CompactEnabled() {
		args = append(args, "--json")
	}
	args = append(args, withStepBudget(prompt, opts.MaxSteps))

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

func (c Codex) Validate(ctx context.Context, cfg RuntimeConfig) error {
	command := EffectiveProviderCommand(c, firstNonEmpty(cfg.Command, c.Command))
	if err := commandPath(command); err != nil {
		return err
	}
	if _, err := c.Version(ctx, RuntimeConfig{Command: command}); err != nil {
		return err
	}
	return nil
}

func (c Codex) Version(ctx context.Context, cfg RuntimeConfig) (string, error) {
	command := EffectiveProviderCommand(c, firstNonEmpty(cfg.Command, c.Command))
	cmd := exec.CommandContext(ctx, command, "--version")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("running %s --version: %w", command, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func codexSandbox(policy AccessPolicy) string {
	if policy.Profile == PermissionProfileRestricted || policy.WriteScope == AccessScopeArtifact {
		return "workspace-write"
	}
	if policy.WriteScope == AccessScopeAll || policy.ReadScope == AccessScopeAll {
		return "danger-full-access"
	}
	return "workspace-write"
}
