package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
	"gitlab.com/ariel-frischer/arc-agent/internal/config"
	"gitlab.com/ariel-frischer/arc-agent/internal/workflow"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize user-level arc-agent configuration and verify dependencies",
	RunE:  runInit,
}

var initOptions = struct {
	yes    bool
	force  bool
	check  bool
	runner string
	agent  string
	model  string
}{}

func init() {
	initCmd.Flags().BoolVarP(&initOptions.yes, "yes", "y", false, "accept recommended defaults without prompting")
	initCmd.Flags().BoolVar(&initOptions.force, "force", false, "overwrite existing config values")
	initCmd.Flags().BoolVar(&initOptions.check, "check", false, "verify setup without writing config")
	initCmd.Flags().StringVar(&initOptions.runner, "runner", "", "workflow runner: auto, agent, or direct")
	initCmd.Flags().StringVar(&initOptions.agent, "agent", "", "agent provider: opencode, codex, or claude")
	initCmd.Flags().StringVar(&initOptions.model, "model", "", "model to use")
}

func runInit(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	reader := bufio.NewReader(cmd.InOrStdin())
	settings, err := selectedInitSettings(cmd, reader)
	if err != nil {
		return err
	}

	out := cmd.OutOrStdout()
	writeInitSection(out, "Config")
	configPath := selectedConfigPath()
	if !initOptions.check {
		if err := writeInitConfig(configPath, settings); err != nil {
			return err
		}
		writeInitOK(out, "config", configPath)
	} else {
		writeInitInfo(out, "config", configPath)
	}
	writeInitOK(out, "runner", settings.Runner)
	writeInitOK(out, "agent", settings.Agent)
	writeInitOK(out, "model", settings.Model)

	if settings.Runner == workflow.DirectRunnerName && !initOptions.check {
		if err := ensureInitDirectAPIKey(cmd, reader); err != nil {
			return err
		}
	}

	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	writeInitDoctor(ctx, out, settings)
	writeInitSection(out, "Ready")
	writeInitInfo(out, "try", `arc-agent new "Design a URL shortener like Bitly"`)
	return nil
}

type initSettings struct {
	Runner string
	Agent  string
	Model  string
}

func selectedInitSettings(cmd *cobra.Command, reader *bufio.Reader) (initSettings, error) {
	runner, err := initChoice(cmd.OutOrStdout(), reader, initOptions.runner, "Runner", "auto", []string{"auto", "direct", "agent"})
	if err != nil {
		return initSettings{}, err
	}
	agentName := strings.TrimSpace(initOptions.agent)
	if agentName == "" {
		agentName = string(agent.NameOpenCode)
		if !initOptions.yes && runner == "agent" {
			agentName, err = promptChoice(cmd.OutOrStdout(), reader, "Agent provider", agentName, []string{"opencode", "codex", "claude"})
			if err != nil {
				return initSettings{}, err
			}
		}
	}
	if _, err := agent.Get(agent.Name(agentName)); err != nil {
		return initSettings{}, err
	}

	defaultModel := workflow.DefaultDirectModel
	if runner == "agent" {
		defaultModel = agent.DefaultModel
	}
	model, err := initText(cmd.OutOrStdout(), reader, initOptions.model, "Model", defaultModel)
	if err != nil {
		return initSettings{}, err
	}
	if runner == workflow.DirectRunnerName && !workflow.DirectModelSupportsJSONSchema(model) {
		return initSettings{}, workflow.UnsupportedDirectModelError(model)
	}

	return initSettings{Runner: runner, Agent: agentName, Model: model}, nil
}

func initChoice(out io.Writer, reader *bufio.Reader, flagValue, label, fallback string, allowed []string) (string, error) {
	value := strings.TrimSpace(flagValue)
	if value != "" {
		return validateInitChoice(label, value, allowed)
	}
	if initOptions.yes || initOptions.check {
		return fallback, nil
	}
	return promptChoice(out, reader, label, fallback, allowed)
}

func promptChoice(out io.Writer, reader *bufio.Reader, label, fallback string, allowed []string) (string, error) {
	if _, err := fmt.Fprintf(out, "%s [%s] (%s): ", label, fallback, strings.Join(allowed, "/")); err != nil {
		return "", err
	}
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("reading %s: %w", strings.ToLower(label), err)
	}
	value := strings.TrimSpace(line)
	if value == "" {
		value = fallback
	}
	return validateInitChoice(label, value, allowed)
}

func validateInitChoice(label, value string, allowed []string) (string, error) {
	for _, candidate := range allowed {
		if value == candidate {
			return value, nil
		}
	}
	return "", fmt.Errorf("%s must be one of: %s", strings.ToLower(label), strings.Join(allowed, ", "))
}

func initText(out io.Writer, reader *bufio.Reader, flagValue, label, fallback string) (string, error) {
	value := strings.TrimSpace(flagValue)
	if value != "" {
		return value, nil
	}
	if initOptions.yes || initOptions.check {
		return fallback, nil
	}
	if _, err := fmt.Fprintf(out, "%s [%s]: ", label, fallback); err != nil {
		return "", err
	}
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("reading %s: %w", strings.ToLower(label), err)
	}
	value = strings.TrimSpace(line)
	if value == "" {
		value = fallback
	}
	return value, nil
}

func writeInitConfig(path string, settings initSettings) error {
	cfg := recommendedInitConfig(settings)
	if !initOptions.force {
		existing, err := config.Load(path)
		if err != nil {
			return err
		}
		mergeInitConfig(existing, cfg)
		cfg = existing
	}
	return config.Save(cfg, path)
}

func recommendedInitConfig(settings initSettings) *config.Config {
	return &config.Config{
		Runner:                  settings.Runner,
		Agent:                   settings.Agent,
		AgentCommand:            settings.Agent,
		Model:                   settings.Model,
		MaxSteps:                50,
		MaxRetries:              2,
		Timeout:                 30 * time.Minute,
		OutputDir:               "designs",
		AgentOutput:             config.BoolPtr(true),
		AgentPermissions:        string(agent.PermissionProfileFull),
		AgentReadScope:          string(agent.AccessScopeAll),
		AgentWriteScope:         string(agent.AccessScopeAll),
		AgentContextScope:       string(agent.ContextScopeWorkspace),
		AgentBash:               string(agent.PermissionAllow),
		AgentWeb:                string(agent.PermissionAllow),
		RenderFormats:           []string{"markdown", "mermaid"},
		ExcalidrawTheme:         "dark",
		ExcalidrawExporter:      "excalirender",
		ExcalidrawExportScale:   2,
	}
}

func mergeInitConfig(existing *config.Config, defaults *config.Config) {
	existing.Runner = defaults.Runner
	existing.Agent = defaults.Agent
	existing.AgentCommand = defaults.AgentCommand
	existing.Model = defaults.Model
	if existing.MaxSteps == 0 {
		existing.MaxSteps = defaults.MaxSteps
	}
	if existing.MaxRetries == 0 {
		existing.MaxRetries = defaults.MaxRetries
	}
	if existing.Timeout == 0 {
		existing.Timeout = defaults.Timeout
	}
	if existing.OutputDir == "" {
		existing.OutputDir = defaults.OutputDir
	}
	if existing.AgentOutput == nil {
		existing.AgentOutput = defaults.AgentOutput
	}
	if existing.AgentPermissions == "" {
		existing.AgentPermissions = defaults.AgentPermissions
	}
	if existing.AgentReadScope == "" {
		existing.AgentReadScope = defaults.AgentReadScope
	}
	if existing.AgentWriteScope == "" {
		existing.AgentWriteScope = defaults.AgentWriteScope
	}
	if existing.AgentContextScope == "" {
		existing.AgentContextScope = defaults.AgentContextScope
	}
	if existing.AgentBash == "" {
		existing.AgentBash = defaults.AgentBash
	}
	if existing.AgentWeb == "" {
		existing.AgentWeb = defaults.AgentWeb
	}
	if len(existing.RenderFormats) == 0 {
		existing.RenderFormats = defaults.RenderFormats
	}
	if existing.ExcalidrawTheme == "" {
		existing.ExcalidrawTheme = defaults.ExcalidrawTheme
	}
	if existing.ExcalidrawExporter == "" {
		existing.ExcalidrawExporter = defaults.ExcalidrawExporter
	}
	if existing.ExcalidrawExportScale == 0 {
		existing.ExcalidrawExportScale = defaults.ExcalidrawExportScale
	}
}

func ensureInitDirectAPIKey(cmd *cobra.Command, reader *bufio.Reader) error {
	secretsPath := config.DefaultSecretsPath()
	secrets, err := config.LoadSecrets(secretsPath)
	if err != nil {
		return err
	}
	if strings.TrimSpace(secrets.OpenCodeGoAPIKey) != "" {
		writeInitOK(cmd.OutOrStdout(), "OpenCode Go API key", filepath.Base(secretsPath))
		return nil
	}
	if _, err := fmt.Fprint(cmd.OutOrStdout(), "Paste OpenCode Go API key: "); err != nil {
		return err
	}
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return fmt.Errorf("reading OpenCode Go API key: %w", err)
	}
	apiKey := strings.TrimSpace(line)
	if apiKey == "" {
		return fmt.Errorf("OpenCode Go API key cannot be empty")
	}
	secrets.OpenCodeGoAPIKey = apiKey
	if err := config.SaveSecrets(secrets, secretsPath); err != nil {
		return err
	}
	writeInitOK(cmd.OutOrStdout(), "OpenCode Go API key", secretsPath)
	return nil
}

func writeInitDoctor(ctx context.Context, out io.Writer, settings initSettings) {
	writeInitSection(out, "Checks")
	writeCommandStatus(ctx, out, "agent "+settings.Agent, settings.Agent)
	for _, dep := range renderDoctorDependencies(config.Config{}) {
		writeCommandStatus(ctx, out, "render dependency "+dep.Name, dep.Command)
	}
}

func writeCommandStatus(ctx context.Context, out io.Writer, label, command string) {
	path, err := exec.LookPath(command)
	if err != nil {
		writeInitWarn(out, label, "missing")
		return
	}
	version := dependencyVersion(ctx, command)
	if version == "" {
		version = path
	}
	writeInitOK(out, label, version)
}

func writeInitSection(out io.Writer, label string) {
	_, _ = fmt.Fprintln(out, initColor("36;1", label))
}

func writeInitOK(out io.Writer, label, value string) {
	_, _ = fmt.Fprintf(out, "  %s %s: %s\n", initColor("32", "OK  "), label, value)
}

func writeInitWarn(out io.Writer, label, value string) {
	_, _ = fmt.Fprintf(out, "  %s %s: %s\n", initColor("33", "WARN"), label, value)
}

func writeInitInfo(out io.Writer, label, value string) {
	_, _ = fmt.Fprintf(out, "  %s: %s\n", label, value)
}

func initColor(code, text string) string {
	if color.NoColor {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func resetInitOptions() {
	configPathOverride = ""
	resetFlagChanged(initCmd.Flags())
	initOptions.yes = false
	initOptions.force = false
	initOptions.check = false
	initOptions.runner = ""
	initOptions.agent = ""
	initOptions.model = ""
}
