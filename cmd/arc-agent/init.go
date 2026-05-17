package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ariel-frischer/arc-agent/internal/agent"
	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/ariel-frischer/arc-agent/internal/workflow"
	"github.com/fatih/color"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize user-level arc-agent configuration and verify dependencies",
	RunE:  runInit,
}

var initOptions = struct {
	yes              bool
	force            bool
	check            bool
	runner           string
	agent            string
	model            string
	openCodeGoAPIKey string
}{}

var initInteractiveTerminal = func(cmd *cobra.Command) bool {
	stdin, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return false
	}
	stdout, ok := cmd.OutOrStdout().(*os.File)
	if !ok {
		return false
	}
	return isatty.IsTerminal(stdin.Fd()) && isatty.IsTerminal(stdout.Fd())
}

var initRawTerminal = func(cmd *cobra.Command) (func(), error) {
	stdin, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return func() {}, nil
	}
	oldState, err := term.MakeRaw(int(stdin.Fd()))
	if err != nil {
		return nil, err
	}
	return func() { _ = term.Restore(int(stdin.Fd()), oldState) }, nil
}

func init() {
	initCmd.Flags().BoolVarP(&initOptions.yes, "yes", "y", false, "accept recommended defaults without prompting")
	initCmd.Flags().BoolVar(&initOptions.force, "force", false, "overwrite existing config values")
	initCmd.Flags().BoolVar(&initOptions.check, "check", false, "verify setup without writing config")
	initCmd.Flags().StringVar(&initOptions.runner, "runner", "", "workflow runner: auto, agent, or direct")
	initCmd.Flags().StringVar(&initOptions.agent, "agent", "", "agent provider: opencode, codex, or claude")
	initCmd.Flags().StringVar(&initOptions.model, "model", "", "model to use")
	initCmd.Flags().StringVar(&initOptions.openCodeGoAPIKey, "opencode-go-api-key", "", "OpenCode Go API key to save for direct runner setup")
}

func runInit(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	out := cmd.OutOrStdout()
	if err := printPrettyVersion(out); err != nil {
		return err
	}

	reader := bufio.NewReader(cmd.InOrStdin())
	settings, err := selectedInitSettings(cmd, reader)
	if err != nil {
		return err
	}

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
	_, _ = fmt.Fprintln(out, "  Try it out:")
	_, _ = fmt.Fprintf(out, "    %s\n", `arc-agent new "Design a URL shortener like Bitly"`)
	return nil
}

type initSettings struct {
	Runner string
	Agent  string
	Model  string
}

func selectedInitSettings(cmd *cobra.Command, reader *bufio.Reader) (initSettings, error) {
	runner, err := initChoice(cmd, reader, initOptions.runner, "Runner", "auto", []string{"auto", "direct", "agent"})
	if err != nil {
		return initSettings{}, err
	}
	agentName := strings.TrimSpace(initOptions.agent)
	if agentName == "" {
		agentName = string(agent.NameOpenCode)
		if !initOptions.yes && runner != workflow.DirectRunnerName {
			agentName, err = initChoice(cmd, reader, "", "Agent provider", agentName, []string{"opencode", "codex", "claude"})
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
	model, err := initModel(cmd, reader, initOptions.model, "Model", defaultModel, initModelChoices(runner, agentName))
	if err != nil {
		return initSettings{}, err
	}
	if runner == workflow.DirectRunnerName && !workflow.DirectModelSupportsJSONSchema(model) {
		return initSettings{}, workflow.UnsupportedDirectModelError(model)
	}

	return initSettings{Runner: runner, Agent: agentName, Model: model}, nil
}

func initChoice(cmd *cobra.Command, reader *bufio.Reader, flagValue, label, fallback string, allowed []string) (string, error) {
	value := strings.TrimSpace(flagValue)
	if value != "" {
		return validateInitChoice(label, value, allowed)
	}
	if initOptions.yes || initOptions.check {
		return fallback, nil
	}
	out := cmd.OutOrStdout()
	if initInteractiveTerminal(cmd) {
		restore, err := initRawTerminal(cmd)
		if err != nil {
			return promptChoice(out, reader, label, fallback, allowed)
		}
		defer restore()
		return promptSelector(out, reader, label, fallback, allowed)
	}
	return promptChoice(out, reader, label, fallback, allowed)
}

const initCustomModelChoice = "custom"

func initModel(cmd *cobra.Command, reader *bufio.Reader, flagValue, label, fallback string, choices []string) (string, error) {
	value := strings.TrimSpace(flagValue)
	if value != "" {
		return value, nil
	}
	if initOptions.yes || initOptions.check {
		return fallback, nil
	}
	for {
		if !initInteractiveTerminal(cmd) {
			model, _, err := promptCustomModel(cmd.OutOrStdout(), reader, fallback)
			return model, err
		}
		restore, err := initRawTerminal(cmd)
		if err != nil {
			model, _, err := promptCustomModel(cmd.OutOrStdout(), reader, fallback)
			return model, err
		}
		selected, err := promptSelector(cmd.OutOrStdout(), reader, label, fallback, choices)
		restore()
		if err != nil {
			return "", err
		}
		if selected != initCustomModelChoice {
			return selected, nil
		}
		model, back, err := promptCustomModel(cmd.OutOrStdout(), reader, fallback)
		if err != nil {
			return "", err
		}
		if !back {
			return model, nil
		}
	}
}

func initModelChoices(runner, agentName string) []string {
	choices := []string{}
	if runner == "auto" || runner == workflow.DirectRunnerName {
		choices = append(choices,
			"opencode-go/kimi-k2.6",
			"opencode-go/kimi-k2.5",
		)
	}
	if runner == "auto" || runner == "agent" {
		switch agentName {
		case string(agent.NameOpenCode):
			choices = append(choices,
				"opencode/minimax-m2.5-free",
				"opencode/gpt-5.5",
				"opencode/claude-sonnet-4-5",
			)
		case string(agent.NameCodex):
			choices = append(choices,
				"gpt-5.3-codex",
				"gpt-5.2-codex",
				"gpt-5.5",
			)
		case string(agent.NameClaude):
			choices = append(choices,
				"sonnet",
				"opus",
				"haiku",
			)
		}
	}
	choices = append(choices, initCustomModelChoice)
	return choices
}

func containsInitChoice(choices []string, want string) bool {
	for _, choice := range choices {
		if choice == want {
			return true
		}
	}
	return false
}

func promptCustomModel(out io.Writer, reader *bufio.Reader, fallback string) (string, bool, error) {
	value, err := initText(out, reader, "", "Custom model", fallback)
	if err != nil {
		return "", false, err
	}
	switch value {
	case "\x1b":
		return "", true, nil
	case "\x03", "\x04":
		return "", false, fmt.Errorf("init interrupted")
	default:
		return value, false, nil
	}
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

func promptSelector(out io.Writer, reader *bufio.Reader, label, fallback string, allowed []string) (string, error) {
	selected := indexOfInitChoice(fallback, allowed)
	if selected < 0 {
		selected = 0
	}
	if err := renderInitSelector(out, label, selected, allowed); err != nil {
		return "", err
	}
	for {
		b, err := reader.ReadByte()
		if err != nil {
			if err == io.EOF {
				return allowed[selected], nil
			}
			return "", fmt.Errorf("reading %s: %w", strings.ToLower(label), err)
		}
		switch b {
		case '\r':
			_, _ = fmt.Fprint(out, acceptInitSelectorCursor(selected, allowed))
			return allowed[selected], nil
		case '\n':
			_, _ = fmt.Fprint(out, acceptInitSelectorCursor(selected, allowed))
			return allowed[selected], nil
		case '\x03':
			_, _ = fmt.Fprint(out, acceptInitSelectorCursor(selected, allowed))
			return "", fmt.Errorf("init interrupted")
		case '\x04':
			_, _ = fmt.Fprint(out, acceptInitSelectorCursor(selected, allowed))
			return "", fmt.Errorf("init interrupted")
		case 'j':
			previous := selected
			selected = (selected + 1) % len(allowed)
			if err := redrawInitSelector(out, label, previous, selected, allowed); err != nil {
				return "", err
			}
		case 'k':
			previous := selected
			selected = (selected + len(allowed) - 1) % len(allowed)
			if err := redrawInitSelector(out, label, previous, selected, allowed); err != nil {
				return "", err
			}
		case '\x1b':
			direction, err := readInitArrow(reader)
			if err != nil {
				return "", fmt.Errorf("reading %s: %w", strings.ToLower(label), err)
			}
			previous := selected
			switch direction {
			case "down":
				selected = (selected + 1) % len(allowed)
			case "up":
				selected = (selected + len(allowed) - 1) % len(allowed)
			}
			if err := redrawInitSelector(out, label, previous, selected, allowed); err != nil {
				return "", err
			}
		}
	}
}

func renderInitSelector(out io.Writer, label string, selected int, allowed []string) error {
	if _, err := fmt.Fprintf(out, "%s\x1b[K\r\n", initColor("36;1", label)); err != nil {
		return err
	}
	if _, err := fmt.Fprint(out, initColor("2", "  Up/down or j/k to move, Enter to choose, Ctrl+C to cancel"), "\x1b[K\r\n"); err != nil {
		return err
	}
	optionWidth := maxInitChoiceWidth(allowed)
	for i, option := range allowed {
		line := initSelectorLine(label, optionWidth, option, i == selected)
		var text string
		if i == selected {
			text = initColor("32;1", line)
		} else {
			text = line
		}
		if _, err := fmt.Fprintf(out, "%s\x1b[K\r\n", text); err != nil {
			return err
		}
	}
	return moveInitSelectorCursorToSelection(out, selected, allowed)
}

func redrawInitSelector(out io.Writer, label string, previousSelected, selected int, allowed []string) error {
	if _, err := fmt.Fprintf(out, "\r\x1b[%dA\r\x1b[J", previousSelected+2); err != nil {
		return err
	}
	return renderInitSelector(out, label, selected, allowed)
}

func initSelectorLine(label string, optionWidth int, option string, selected bool) string {
	prefix := "    "
	if selected {
		prefix = "  > "
	}
	return fmt.Sprintf("%s%-*s  %s", prefix, optionWidth, option, initChoiceDescription(label, option))
}

func moveInitSelectorCursorToSelection(out io.Writer, selected int, allowed []string) error {
	linesUp := len(allowed) - selected
	if _, err := fmt.Fprintf(out, "\x1b[%dA\r  ", linesUp); err != nil {
		return err
	}
	return nil
}

func acceptInitSelectorCursor(selected int, allowed []string) string {
	return fmt.Sprintf("\x1b[%dB\r\n", len(allowed)-selected)
}

func initSelectorLineCount(allowed []string) int {
	return len(allowed) + 2
}

func maxInitChoiceWidth(allowed []string) int {
	width := 0
	for _, option := range allowed {
		if len(option) > width {
			width = len(option)
		}
	}
	return width
}

func initChoiceDescription(label, option string) string {
	switch label {
	case "Runner":
		switch option {
		case "auto":
			return "Recommended; chooses direct or agent automatically."
		case "direct":
			return "Uses OpenCode Go API models; no local AI CLI."
		case "agent":
			return "Uses OpenCode, Codex, or Claude Code CLI."
		}
	case "Agent provider":
		switch option {
		case "opencode":
			return "Recommended local CLI for most users."
		case "codex":
			return "Uses Codex CLI installed on this machine."
		case "claude":
			return "Uses Claude Code CLI installed on this machine."
		}
	case "Model":
		switch {
		case strings.HasPrefix(option, "opencode-go/"):
			return "OpenCode Go API direct/auto model."
		case strings.HasPrefix(option, "opencode/"):
			return "OpenCode CLI agent model."
		case strings.HasPrefix(option, "gpt-"):
			return "Codex/OpenAI model."
		case option == "sonnet" || option == "opus" || option == "haiku":
			return "Claude Code model shortcut."
		case option == initCustomModelChoice:
			return "Type any model id manually."
		}
	}
	return ""
}

func readInitArrow(reader *bufio.Reader) (string, error) {
	seq, err := reader.Peek(2)
	if err != nil {
		return "", nil
	}
	if seq[0] != '[' {
		return "", nil
	}
	_, _ = reader.ReadByte()
	key, _ := reader.ReadByte()
	switch key {
	case 'A':
		return "up", nil
	case 'B':
		return "down", nil
	default:
		return "", nil
	}
}

func indexOfInitChoice(value string, allowed []string) int {
	for i, candidate := range allowed {
		if candidate == value {
			return i
		}
	}
	return -1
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
	maxRetries := 2
	if settings.Runner != "agent" {
		maxRetries = workflow.DefaultDirectMaxRetries
	}
	return &config.Config{
		Runner:                settings.Runner,
		Agent:                 settings.Agent,
		AgentCommand:          settings.Agent,
		Model:                 settings.Model,
		MaxSteps:              50,
		MaxRetries:            maxRetries,
		Timeout:               30 * time.Minute,
		OutputDir:             "designs",
		AgentOutput:           config.BoolPtr(true),
		AgentPermissions:      string(agent.PermissionProfileFull),
		AgentReadScope:        string(agent.AccessScopeAll),
		AgentWriteScope:       string(agent.AccessScopeAll),
		AgentContextScope:     string(agent.ContextScopeWorkspace),
		AgentBash:             string(agent.PermissionAllow),
		AgentWeb:              string(agent.PermissionAllow),
		RenderFormats:         []string{"markdown", "mermaid"},
		ExcalidrawTheme:       "dark",
		ExcalidrawExporter:    "excalirender",
		ExcalidrawExportScale: 2,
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
	if apiKey := selectedInitOpenCodeGoAPIKey(); apiKey != "" {
		secrets.OpenCodeGoAPIKey = apiKey
		if err := config.SaveSecrets(secrets, secretsPath); err != nil {
			return err
		}
		writeInitOK(cmd.OutOrStdout(), "OpenCode Go API key", secretsPath)
		return nil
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

func selectedInitOpenCodeGoAPIKey() string {
	if value := strings.TrimSpace(initOptions.openCodeGoAPIKey); value != "" {
		return value
	}
	for _, name := range []string{"OPENCODE_GO_API_KEY", "OPENCODE_ZEN_API_KEY", "OPENCODE_API_KEY"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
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
	initOptions.openCodeGoAPIKey = ""
}
