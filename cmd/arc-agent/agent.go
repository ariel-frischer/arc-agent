package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/ariel-frischer/arc-agent/internal/agent"
	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/spf13/cobra"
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
	agent        string
	model        string
	workDir      string
	contextScope string
	quiet        bool
	dryRun       bool
	maxSteps     int
	timeout      time.Duration
}

func init() {
	agentDoctorCmd.Flags().StringVar(&agentRunOptions.agent, "agent", "", "agent provider: opencode, codex, or claude")
	agentRunCmd.Flags().StringVar(&agentRunOptions.agent, "agent", "", "agent provider: opencode, codex, or claude")
	agentRunCmd.Flags().StringVarP(&agentRunOptions.model, "model", "m", "", "model to use")
	agentRunCmd.Flags().StringVar(&agentRunOptions.workDir, "workdir", "", "working directory for the agent")
	agentRunCmd.Flags().StringVar(&agentRunOptions.contextScope, "agent-context-scope", "", "agent project context scope: workspace or cwd (default workspace)")
	agentRunCmd.Flags().BoolVarP(&agentRunOptions.quiet, "quiet", "q", true, "deprecated; OpenCode run output is controlled by OpenCode")
	agentRunCmd.Flags().BoolVar(&agentRunOptions.dryRun, "dry-run", false, "print the agent command without executing it")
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

	name, provider, err := selectedProvider(commandFlagChanged(cmd, "agent"), agentRunOptions.agent, cfg)
	if err != nil {
		return err
	}
	agentFlagChanged := commandFlagChanged(cmd, "agent")
	commandName := selectedAgentCommand(agentFlagChanged, provider, cfg)
	version, err := provider.Version(ctx, agent.RuntimeConfig{Command: commandName})
	if err != nil {
		return err
	}
	if err := provider.Validate(ctx, agent.RuntimeConfig{Command: commandName, Model: firstNonEmpty(cfg.Model, agent.DefaultModel)}); err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	if _, err := fmt.Fprintf(out, "agent: %s\n", name); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "command: %s\n", commandName); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "version: %s\n", version); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "model: %s\n", firstNonEmpty(cfg.Model, agent.DefaultModel)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "mode: non-interactive %s CLI\n", name); err != nil {
		return err
	}
	return writeRenderDoctor(ctx, out, *cfg)
}

type renderDoctorDependency struct {
	Name        string
	Command     string
	Formats     []string
	InstallHint string
}

func writeRenderDoctor(ctx context.Context, out interface {
	Write([]byte) (int, error)
}, cfg config.Config) error {
	if _, err := fmt.Fprintln(out, "render formats: markdown, mermaid, excalidraw"); err != nil {
		return err
	}
	for _, dep := range renderDoctorDependencies(cfg) {
		if err := writeRenderDependencyStatus(ctx, out, dep); err != nil {
			return err
		}
	}
	return nil
}

func renderDoctorDependencies(cfg config.Config) []renderDoctorDependency {
	excalirenderCommand := strings.TrimSpace(cfg.ExcalidrawExportCommand)
	if excalirenderCommand == "" {
		excalirenderCommand = "excalirender"
	}
	return []renderDoctorDependency{
		{
			Name:        "mmdc",
			Command:     "mmdc",
			Formats:     []string{"svg", "png", "excalidraw SVG layout"},
			InstallHint: "npm install -g @mermaid-js/mermaid-cli",
		},
		{
			Name:        "excalirender",
			Command:     excalirenderCommand,
			Formats:     []string{"excalidraw-svg", "excalidraw-png"},
			InstallHint: "curl -fsSL https://raw.githubusercontent.com/JonRC/excalirender/main/install.sh | sh",
		},
	}
}

func writeRenderDependencyStatus(ctx context.Context, out interface {
	Write([]byte) (int, error)
}, dep renderDoctorDependency) error {
	path, err := exec.LookPath(dep.Command)
	if err != nil {
		if _, writeErr := fmt.Fprintf(out, "render dependency %s: missing\n", dep.Name); writeErr != nil {
			return writeErr
		}
		if _, writeErr := fmt.Fprintf(out, "  enables: %s\n", strings.Join(dep.Formats, ", ")); writeErr != nil {
			return writeErr
		}
		_, writeErr := fmt.Fprintf(out, "  install: %s\n", dep.InstallHint)
		return writeErr
	}

	version := dependencyVersion(ctx, dep.Command)
	if version == "" {
		version = "version unavailable"
	}
	if _, writeErr := fmt.Fprintf(out, "render dependency %s: available (%s) at %s\n", dep.Name, version, path); writeErr != nil {
		return writeErr
	}
	_, writeErr := fmt.Fprintf(out, "  enables: %s\n", strings.Join(dep.Formats, ", "))
	return writeErr
}

func dependencyVersion(ctx context.Context, command string) string {
	out, err := exec.CommandContext(ctx, command, "--version").CombinedOutput()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func runAgentRun(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(selectedConfigPath())
	if err != nil {
		return err
	}
	name, provider, err := selectedProvider(commandFlagChanged(cmd, "agent"), agentRunOptions.agent, cfg)
	if err != nil {
		return err
	}

	agentFlagChanged := commandFlagChanged(cmd, "agent")
	model := selectedAgentModel(commandFlagChanged(cmd, "model"), agentFlagChanged, agentRunOptions.model, cfg)
	maxSteps := agentRunOptions.maxSteps
	if maxSteps <= 0 {
		maxSteps = cfg.MaxSteps
	}
	workDir := cfg.WorkDir
	if commandFlagChanged(cmd, "workdir") {
		workDir = agentRunOptions.workDir
	}
	contextScope := agent.ContextScope(firstFlagOrConfig(cmd, "agent-context-scope", agentRunOptions.contextScope, cfg.AgentContextScope))
	contextScope = agent.EffectiveContextScope(contextScope)
	if !agent.ValidContextScope(contextScope) {
		return fmt.Errorf("unknown agent context scope %q (valid: workspace, cwd)", contextScope)
	}
	timeout := agentRunOptions.timeout
	if !commandFlagChanged(cmd, "timeout") && cfg.Timeout > 0 {
		timeout = cfg.Timeout
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
	defer cancel()

	execCmd, err := provider.BuildCommand(ctx, args[0], agent.RunOptions{
		Command:      selectedAgentCommand(agentFlagChanged, provider, cfg),
		Model:        model,
		WorkDir:      workDir,
		ContextScope: contextScope,
		Quiet:        agentRunOptions.quiet,
		MaxSteps:     maxSteps,
		CodexOutput:  codexOutputOptions(cfg.CodexOutput),
		CleanOutput:  cleanOutputOptions(cfg.Cclean),
	})
	if err != nil {
		return err
	}

	if agentRunOptions.dryRun {
		out := cmd.OutOrStdout()
		if _, err := fmt.Fprintf(out, "provider: %s\n", name); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "command: %s\n", shellArgs(execCmd.Args)); err != nil {
			return err
		}
		if workDir != "" {
			if _, err := fmt.Fprintf(out, "workdir: %s\n", workDir); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(out, "context_scope: %s\n", contextScope); err != nil {
			return err
		}
		_, err := fmt.Fprintf(out, "timeout: %s\n", timeout)
		return err
	}

	stdout := cmd.OutOrStdout()
	if name == agent.NameCodex && codexOutputOptions(cfg.CodexOutput).CompactEnabled() {
		formatter := agent.NewCodexFormatterWriterWithOptions(agent.CodexFormatterOptions{
			MaxLines:     codexOutputOptions(cfg.CodexOutput).LineLimit(),
			ColorEnabled: codexOutputOptions(cfg.CodexOutput).ColorEnabled(),
			Writer:       stdout,
		})
		defer formatter.Flush()
		execCmd.Stdout = formatter
	} else if name == agent.NameClaude && !cleanOutputOptions(cfg.Cclean).RawEnabled() {
		formatter := agent.NewClaudeFormatterWriter(cleanOutputOptions(cfg.Cclean), stdout)
		defer formatter.Flush()
		execCmd.Stdout = formatter
	} else {
		execCmd.Stdout = stdout
	}
	execCmd.Stderr = cmd.ErrOrStderr()
	execCmd.Stdin = os.Stdin
	return execCmd.Run()
}

func codexOutputOptions(cfg config.CodexOutputConfig) agent.CodexOutputOptions {
	return agent.CodexOutputOptions{
		Mode:               cfg.Mode,
		MaxLinesPerMessage: cfg.MaxLinesPerMessage,
		Color:              cfg.Color,
	}
}

func cleanOutputOptions(cfg config.CcleanConfig) agent.CleanOutputOptions {
	return agent.CleanOutputOptions{
		Verbose:     cfg.Verbose,
		LineNumbers: cfg.LineNumbers,
		Style:       cfg.Style,
	}
}

func selectedProvider(flagChanged bool, flagValue string, cfg *config.Config) (agent.Name, agent.Provider, error) {
	name := agent.EffectiveName(cfg.Agent)
	if cfg.Agent == "" && cfg.AgentPreset != "" {
		name = agent.EffectiveName(cfg.AgentPreset)
	}
	if flagChanged {
		name = agent.EffectiveName(flagValue)
	}
	provider, err := agent.Get(name)
	if err != nil {
		return "", nil, err
	}
	return name, provider, nil
}

func selectedAgentCommand(agentFlagChanged bool, provider agent.Provider, cfg *config.Config) string {
	if agentFlagChanged {
		return provider.DefaultCommand()
	}
	return agent.EffectiveProviderCommand(provider, cfg.AgentCommand)
}

func selectedAgentModel(modelFlagChanged, agentFlagChanged bool, flagValue string, cfg *config.Config) string {
	if modelFlagChanged {
		return firstNonEmpty(flagValue, agent.DefaultModel)
	}
	if agentFlagChanged {
		return agent.DefaultModel
	}
	return firstNonEmpty(cfg.Model, agent.DefaultModel)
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
