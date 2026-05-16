package agent

import (
	"context"
	"encoding/json"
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
	policy := workspaceSandboxPolicy(opts.AccessPolicy, workDir, opts.ContextScope)
	if policy.Profile == PermissionProfileFull && agentUsesCallerContext(workDir, opts.ContextScope) {
		args = append(args, "--dangerously-skip-permissions")
	} else if policy.Profile == PermissionProfileFull {
		args = append(args, "--permission-mode", "bypassPermissions")
	}
	if !agentUsesCallerContext(workDir, opts.ContextScope) {
		settings, err := claudeWorkspaceSandboxSettings()
		if err != nil {
			return nil, err
		}
		args = append(args,
			"--settings", settings,
			"--setting-sources", "project,local",
			"--no-session-persistence",
			"--strict-mcp-config",
			"--mcp-config", `{"mcpServers":{}}`,
			"--disable-slash-commands",
			"--tools", "Bash,Read,Write,Edit,Glob,Grep",
		)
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

func claudeWorkspaceSandboxSettings() (string, error) {
	settings := map[string]interface{}{
		"sandbox": map[string]interface{}{
			"enabled":                  true,
			"failIfUnavailable":        true,
			"autoAllowBashIfSandboxed": true,
			"allowUnsandboxedCommands": false,
			"filesystem": map[string]interface{}{
				"denyRead":  []string{"~/"},
				"allowRead": []string{"."},
			},
		},
	}
	data, err := json.Marshal(settings)
	if err != nil {
		return "", fmt.Errorf("marshaling claude sandbox settings: %w", err)
	}
	return string(data), nil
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
