package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
	"gitlab.com/ariel-frischer/arc-agent/internal/config"
)

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Run and inspect the configured AI agent",
}

var agentDoctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check the default OpenCode agent setup",
	RunE:  runAgentDoctor,
}

var agentRunCmd = &cobra.Command{
	Use:   "run <prompt>",
	Short: "Run one non-interactive OpenCode session",
	Args:  cobra.ExactArgs(1),
	RunE:  runAgentRun,
}

var agentRunOptions struct {
	model    string
	workDir  string
	quiet    bool
	dryRun   bool
	maxSteps int
	timeout  time.Duration
}

func init() {
	agentRunCmd.Flags().StringVarP(&agentRunOptions.model, "model", "m", "", "model to use")
	agentRunCmd.Flags().StringVar(&agentRunOptions.workDir, "workdir", "", "working directory for the agent")
	agentRunCmd.Flags().BoolVarP(&agentRunOptions.quiet, "quiet", "q", true, "deprecated; OpenCode run output is controlled by OpenCode")
	agentRunCmd.Flags().BoolVar(&agentRunOptions.dryRun, "dry-run", false, "print the opencode command without executing it")
	agentRunCmd.Flags().IntVar(&agentRunOptions.maxSteps, "max-steps", 0, "agent step budget injected into the prompt")
	agentRunCmd.Flags().DurationVar(&agentRunOptions.timeout, "timeout", 30*time.Minute, "maximum runtime")

	agentCmd.AddCommand(agentDoctorCmd)
	agentCmd.AddCommand(agentRunCmd)
}

func runAgentDoctor(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(selectedConfigPath())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(cmd.Context(), 15*time.Second)
	defer cancel()

	runner := agent.NewOpenCode()
	if cfg.AgentCommand != "" {
		runner.Command = cfg.AgentCommand
	}
	version, err := runner.Version(ctx)
	if err != nil {
		return err
	}
	if err := runner.Validate(ctx); err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	if _, err := fmt.Fprintf(out, "agent: %s\n", agent.DefaultPreset); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "command: %s\n", runner.Command); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "version: %s\n", version); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "model: %s\n", firstNonEmpty(cfg.Model, agent.DefaultModel)); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out, "mode: non-interactive opencode run"); err != nil {
		return err
	}
	return nil
}

func runAgentRun(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(selectedConfigPath())
	if err != nil {
		return err
	}
	if cfg.AgentPreset != "" && cfg.AgentPreset != agent.DefaultPreset {
		return fmt.Errorf("unsupported agent_preset %q (supported: %s)", cfg.AgentPreset, agent.DefaultPreset)
	}

	model := firstNonEmpty(agentRunOptions.model, cfg.Model, agent.DefaultModel)
	maxSteps := agentRunOptions.maxSteps
	if maxSteps <= 0 {
		maxSteps = cfg.MaxSteps
	}
	workDir := cfg.WorkDir
	if commandFlagChanged(cmd, "workdir") {
		workDir = agentRunOptions.workDir
	}
	timeout := agentRunOptions.timeout
	if !commandFlagChanged(cmd, "timeout") && cfg.Timeout > 0 {
		timeout = cfg.Timeout
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
	defer cancel()

	runner := agent.NewOpenCode()
	if cfg.AgentCommand != "" {
		runner.Command = cfg.AgentCommand
	}
	execCmd := runner.BuildCommand(ctx, args[0], agent.RunOptions{
		Model:    model,
		WorkDir:  workDir,
		Quiet:    agentRunOptions.quiet,
		MaxSteps: maxSteps,
	})

	if agentRunOptions.dryRun {
		out := cmd.OutOrStdout()
		if _, err := fmt.Fprintln(out, shellArgs(execCmd.Args)); err != nil {
			return err
		}
		if workDir != "" {
			if _, err := fmt.Fprintf(out, "workdir: %s\n", workDir); err != nil {
				return err
			}
		}
		_, err := fmt.Fprintf(out, "timeout: %s\n", timeout)
		return err
	}

	execCmd.Stdout = cmd.OutOrStdout()
	execCmd.Stderr = cmd.ErrOrStderr()
	execCmd.Stdin = os.Stdin
	return execCmd.Run()
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func shellArgs(args []string) string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = shellQuote(arg)
	}
	return strings.Join(quoted, " ")
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if strings.IndexFunc(s, func(r rune) bool {
		return r != '-' && r != '_' && r != '/' && r != '.' && r != ':' &&
			(r < '0' || r > '9') &&
			(r < 'A' || r > 'Z') &&
			(r < 'a' || r > 'z')
	}) == -1 {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}
