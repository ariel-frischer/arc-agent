package main

import (
	"bufio"
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ariel-frischer/arc-agent/internal/agent"
	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func TestInitCommandWritesRecommendedDefaultsWithYes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	resetInitOptions()
	initOptions.yes = true

	if err := runInit(cmd, nil); err != nil {
		t.Fatalf("init: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("loading config: %v", err)
	}
	if cfg.Runner != "auto" {
		t.Fatalf("runner = %q, want auto", cfg.Runner)
	}
	if cfg.Agent != "opencode" {
		t.Fatalf("agent = %q, want opencode", cfg.Agent)
	}
	if cfg.Model != "opencode-go/kimi-k2.6" {
		t.Fatalf("model = %q, want opencode-go/kimi-k2.6", cfg.Model)
	}
	if !strings.Contains(output.String(), "Ready") {
		t.Fatalf("output %q missing Ready section", output.String())
	}
	if !strings.Contains(output.String(), "Try it out:\n") {
		t.Fatalf("output %q missing try label newline", output.String())
	}
	if !strings.Contains(output.String(), `    arc-agent new "Design a URL shortener like Bitly"`) {
		t.Fatalf("output %q missing copyable try command", output.String())
	}
}

func TestInitCommandPromptsForOpenCodeGoAPIKeyWhenDirectSelected(t *testing.T) {
	configDir := t.TempDir()
	path := filepath.Join(configDir, "custom-config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)
	t.Setenv("XDG_CONFIG_HOME", configDir)

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	cmd.SetIn(strings.NewReader("direct\n\nopencode-go-key\n"))
	resetInitOptions()

	if err := runInit(cmd, nil); err != nil {
		t.Fatalf("init: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("loading config: %v", err)
	}
	if cfg.Runner != "direct" {
		t.Fatalf("runner = %q, want direct", cfg.Runner)
	}
	if cfg.Model != "opencode-go/kimi-k2.6" {
		t.Fatalf("model = %q, want opencode-go/kimi-k2.6", cfg.Model)
	}
	secrets, err := config.LoadSecrets(filepath.Join(configDir, "arc-agent", "secrets.yaml"))
	if err != nil {
		t.Fatalf("loading secrets: %v", err)
	}
	if secrets.OpenCodeGoAPIKey != "opencode-go-key" {
		t.Fatalf("OpenCodeGoAPIKey = %q, want saved key", secrets.OpenCodeGoAPIKey)
	}
	if !strings.Contains(output.String(), "Paste OpenCode Go API key") {
		t.Fatalf("output %q missing API key prompt", output.String())
	}
}

func TestInitCommandUsesInteractiveSelectorForChoices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)

	previousTerminal := initInteractiveTerminal
	initInteractiveTerminal = func(*cobra.Command) bool { return true }
	t.Cleanup(func() { initInteractiveTerminal = previousTerminal })

	rawModeEnabled := false
	rawModeRestored := false
	previousRawMode := initRawTerminal
	initRawTerminal = func(*cobra.Command) (func(), error) {
		rawModeEnabled = true
		return func() { rawModeRestored = true }, nil
	}
	t.Cleanup(func() { initRawTerminal = previousRawMode })

	previousNoColor := color.NoColor
	color.NoColor = false
	t.Cleanup(func() { color.NoColor = previousNoColor })

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	cmd.SetIn(strings.NewReader("\x1b[B\r\n\r\n"))
	resetInitOptions()
	initOptions.openCodeGoAPIKey = "selector-key"

	if err := runInit(cmd, nil); err != nil {
		t.Fatalf("init: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("loading config: %v", err)
	}
	if cfg.Runner != "direct" {
		t.Fatalf("runner = %q, want direct", cfg.Runner)
	}
	if cfg.Model != "opencode-go/kimi-k2.6" {
		t.Fatalf("model = %q, want opencode-go/kimi-k2.6", cfg.Model)
	}
	if !strings.Contains(output.String(), "\x1b[") {
		t.Fatalf("output %q missing ANSI selector color", output.String())
	}
	for _, line := range logoLines {
		if !strings.Contains(output.String(), line) {
			t.Fatalf("output %q missing init banner line %q", output.String(), line)
		}
	}
	if strings.Contains(output.String(), "(auto/direct/agent):") {
		t.Fatalf("output %q used typed choice prompt", output.String())
	}
	if !rawModeEnabled {
		t.Fatal("raw terminal mode was not enabled for selector")
	}
	if !rawModeRestored {
		t.Fatal("raw terminal mode was not restored after selector")
	}
}

func TestInitSelectorRendersChoicesOnSeparateLinesWithSelectedIndicator(t *testing.T) {
	previousNoColor := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = previousNoColor })

	var output bytes.Buffer
	if err := renderInitSelector(&output, "Runner", 1, []string{"auto", "direct", "agent"}); err != nil {
		t.Fatalf("rendering selector: %v", err)
	}

	got := output.String()
	if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
		t.Fatalf("output %q used bare LF; raw terminal rendering needs CRLF", got)
	}
	if !strings.Contains(got, "Runner\x1b[K\r\n") {
		t.Fatalf("output %q missing label line", got)
	}
	if !strings.Contains(got, "Up/down or j/k to move, Enter to choose, Ctrl+C to cancel") {
		t.Fatalf("output %q missing selector controls", got)
	}
	for _, line := range []string{
		"    auto    Recommended; chooses direct or agent automatically.\x1b[K\r\n",
		"  > direct  Uses OpenCode Go API models; no local AI CLI.\x1b[K\r\n",
		"    agent   Uses OpenCode, Codex, or Claude Code CLI.\x1b[K\r\n",
	} {
		if !strings.Contains(got, line) {
			t.Fatalf("output %q missing selector line %q", got, line)
		}
	}
}

func TestInitSelectorDescribesAgentProviderChoicesForFirstTimeUsers(t *testing.T) {
	previousNoColor := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = previousNoColor })

	var output bytes.Buffer
	if err := renderInitSelector(&output, "Agent provider", 0, []string{"opencode", "codex", "claude"}); err != nil {
		t.Fatalf("rendering selector: %v", err)
	}

	got := output.String()
	for _, line := range []string{
		"  > opencode  Recommended local CLI for most users.\x1b[K\r\n",
		"    codex     Uses Codex CLI installed on this machine.\x1b[K\r\n",
		"    claude    Uses Claude Code CLI installed on this machine.\x1b[K\r\n",
	} {
		if !strings.Contains(got, line) {
			t.Fatalf("output %q missing selector line %q", got, line)
		}
	}
}

func TestInitModelChoicesIncludeDirectAgentAndCustomOptions(t *testing.T) {
	got := initModelChoices("auto", string(agent.NameOpenCode))
	for _, want := range []string{
		"opencode-go/kimi-k2.6",
		"opencode-go/kimi-k2.5",
		"opencode/minimax-m2.5-free",
		"opencode/gpt-5.5",
		initCustomModelChoice,
	} {
		if !containsInitChoice(got, want) {
			t.Fatalf("choices %#v missing %q", got, want)
		}
	}
	if got[len(got)-1] != initCustomModelChoice {
		t.Fatalf("last choice = %q, want custom", got[len(got)-1])
	}
}

func TestInitModelChoicesVaryByAgentProvider(t *testing.T) {
	tests := map[string]string{
		"opencode": "opencode/minimax-m2.5-free",
		"codex":    "gpt-5.3-codex",
		"claude":   "sonnet",
	}

	for provider, want := range tests {
		t.Run(provider, func(t *testing.T) {
			got := initModelChoices("agent", provider)
			if !containsInitChoice(got, want) {
				t.Fatalf("choices %#v missing %q", got, want)
			}
			if got[len(got)-1] != initCustomModelChoice {
				t.Fatalf("last choice = %q, want custom", got[len(got)-1])
			}
		})
	}
}

func TestInitModelSelectorCustomPromptsForTypedModel(t *testing.T) {
	resetInitOptions()

	previousTerminal := initInteractiveTerminal
	initInteractiveTerminal = func(*cobra.Command) bool { return true }
	t.Cleanup(func() { initInteractiveTerminal = previousTerminal })

	rawModeRestored := false
	previousRawMode := initRawTerminal
	initRawTerminal = func(*cobra.Command) (func(), error) {
		return func() { rawModeRestored = true }, nil
	}
	t.Cleanup(func() { initRawTerminal = previousRawMode })

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	cmd.SetIn(&customModelRestoreReader{t: t, restored: &rawModeRestored})

	model, err := initModel(cmd, bufio.NewReader(cmd.InOrStdin()), "", "Model", "opencode-go/kimi-k2.6", []string{"opencode-go/kimi-k2.6", "opencode-go/kimi-k2.5", initCustomModelChoice})
	if err != nil {
		t.Fatalf("initModel: %v", err)
	}
	if model != "typed-model" {
		t.Fatalf("model = %q, want typed-model", model)
	}
	if !strings.Contains(output.String(), "Custom model") {
		t.Fatalf("output %q missing custom prompt", output.String())
	}
}

func TestInitModelCustomEscapeReturnsToSelector(t *testing.T) {
	resetInitOptions()

	previousTerminal := initInteractiveTerminal
	initInteractiveTerminal = func(*cobra.Command) bool { return true }
	t.Cleanup(func() { initInteractiveTerminal = previousTerminal })

	previousRawMode := initRawTerminal
	initRawTerminal = func(*cobra.Command) (func(), error) {
		return func() {}, nil
	}
	t.Cleanup(func() { initRawTerminal = previousRawMode })

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	cmd.SetIn(strings.NewReader("\x1b[B\x1b[B\r\x1b\n\x1b[B\r"))

	model, err := initModel(cmd, bufio.NewReader(cmd.InOrStdin()), "", "Model", "opencode-go/kimi-k2.6", []string{"opencode-go/kimi-k2.6", "opencode-go/kimi-k2.5", initCustomModelChoice})
	if err != nil {
		t.Fatalf("initModel: %v", err)
	}
	if model != "opencode-go/kimi-k2.5" {
		t.Fatalf("model = %q, want opencode-go/kimi-k2.5", model)
	}
	if got := strings.Count(output.String(), "Model"); got < 2 {
		t.Fatalf("output %q should render model selector again after escape", output.String())
	}
}

func TestInitSelectorTreatsCtrlCAsInterrupt(t *testing.T) {
	var output bytes.Buffer
	_, err := promptSelector(&output, bufio.NewReader(strings.NewReader("\x03")), "Runner", "auto", []string{"auto", "direct", "agent"})
	if err == nil {
		t.Fatal("promptSelector returned nil error, want interrupt")
	}
	if !strings.Contains(err.Error(), "interrupted") {
		t.Fatalf("error = %v, want interrupted", err)
	}
}

func TestInitSelectorEnterDoesNotReadPastCarriageReturn(t *testing.T) {
	var output bytes.Buffer
	input := &countingReader{chunks: [][]byte{{'\r'}, {'x'}}}

	selected, err := promptSelector(&output, bufio.NewReader(input), "Runner", "auto", []string{"auto", "direct", "agent"})
	if err != nil {
		t.Fatalf("promptSelector: %v", err)
	}
	if selected != "auto" {
		t.Fatalf("selected = %q, want auto", selected)
	}
	if input.reads != 1 {
		t.Fatalf("input reads = %d, want 1; Enter must not wait for another byte", input.reads)
	}
}

func TestInitSelectorRedrawDoesNotLeaveDuplicateLabels(t *testing.T) {
	previousNoColor := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = previousNoColor })

	var output bytes.Buffer
	_, err := promptSelector(&output, bufio.NewReader(strings.NewReader("\x1b[B\x1b[B\x1b[A\r")), "Runner", "auto", []string{"auto", "direct", "agent"})
	if err != nil {
		t.Fatalf("promptSelector: %v", err)
	}

	screen := visibleInitSelectorScreen(output.String(), []string{"auto", "direct", "agent"})
	if got := strings.Count(screen, "Runner"); got != 1 {
		t.Fatalf("visible selector has %d Runner labels, want 1:\n%s", got, screen)
	}
	if !strings.Contains(screen, "  > direct") {
		t.Fatalf("visible selector %q missing final selected option", screen)
	}
}

func TestInitSelectorLinesFitNarrowTerminals(t *testing.T) {
	for _, test := range []struct {
		label   string
		allowed []string
	}{
		{label: "Runner", allowed: []string{"auto", "direct", "agent"}},
		{label: "Agent provider", allowed: []string{"opencode", "codex", "claude"}},
	} {
		t.Run(test.label, func(t *testing.T) {
			optionWidth := maxInitChoiceWidth(test.allowed)
			for _, option := range test.allowed {
				line := initSelectorLine(test.label, optionWidth, option, false)
				if got := len(line); got > 72 {
					t.Fatalf("%s/%s line width = %d, want <= 72: %q", test.label, option, got, line)
				}
			}
		})
	}
}

func TestInitSelectorLeavesCursorOnSelectedIndicator(t *testing.T) {
	previousNoColor := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = previousNoColor })

	var output bytes.Buffer
	if err := renderInitSelector(&output, "Runner", 1, []string{"auto", "direct", "agent"}); err != nil {
		t.Fatalf("rendering selector: %v", err)
	}

	if !strings.HasSuffix(output.String(), "\x1b[2A\r  ") {
		t.Fatalf("output %q should end by moving cursor to selected indicator", output.String())
	}
}

func TestInitSelectorEnterMovesCursorBelowMenu(t *testing.T) {
	var output bytes.Buffer
	_, err := promptSelector(&output, bufio.NewReader(strings.NewReader("\r")), "Runner", "auto", []string{"auto", "direct", "agent"})
	if err != nil {
		t.Fatalf("promptSelector: %v", err)
	}

	if !strings.HasSuffix(output.String(), "\x1b[3B\r\n") {
		t.Fatalf("output %q should move cursor below menu before returning", output.String())
	}
}

func visibleInitSelectorScreen(rendered string, allowed []string) string {
	lines := strings.Split(rendered, "\r\n")
	count := initSelectorLineCount(allowed)
	if len(lines) <= count {
		return rendered
	}
	start := len(lines) - count - 1
	if lines[len(lines)-1] == "" {
		start = len(lines) - count - 2
	}
	if start < 0 {
		start = 0
	}
	return strings.Join(lines[start:len(lines)-1], "\n")
}

type countingReader struct {
	chunks [][]byte
	reads  int
}

func (r *countingReader) Read(p []byte) (int, error) {
	if r.reads >= len(r.chunks) {
		return 0, io.EOF
	}
	chunk := r.chunks[r.reads]
	r.reads++
	copy(p, chunk)
	return len(chunk), nil
}

type customModelRestoreReader struct {
	t        *testing.T
	restored *bool
	calls    int
}

func (r *customModelRestoreReader) Read(p []byte) (int, error) {
	var data string
	switch r.calls {
	case 0:
		data = "\x1b[B\x1b[B\r"
	case 1:
		if !*r.restored {
			r.t.Fatal("raw terminal mode was not restored before custom model input")
		}
		data = "typed-model\n"
	default:
		return 0, io.EOF
	}
	r.calls++
	copy(p, data)
	return len(data), nil
}

func TestInitCommandFlagsSkipAllPromptsForDirectRunner(t *testing.T) {
	configDir := t.TempDir()
	path := filepath.Join(configDir, "config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)
	t.Setenv("XDG_CONFIG_HOME", configDir)

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	cmd.SetIn(strings.NewReader(""))
	resetInitOptions()
	initOptions.runner = "direct"
	initOptions.agent = "codex"
	initOptions.model = "kimi-k2.6"
	initOptions.openCodeGoAPIKey = "flag-key"

	if err := runInit(cmd, nil); err != nil {
		t.Fatalf("init: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("loading config: %v", err)
	}
	if cfg.Runner != "direct" {
		t.Fatalf("runner = %q, want direct", cfg.Runner)
	}
	if cfg.Agent != "codex" {
		t.Fatalf("agent = %q, want codex", cfg.Agent)
	}
	secrets, err := config.LoadSecrets(filepath.Join(configDir, "arc-agent", "secrets.yaml"))
	if err != nil {
		t.Fatalf("loading secrets: %v", err)
	}
	if secrets.OpenCodeGoAPIKey != "flag-key" {
		t.Fatalf("OpenCodeGoAPIKey = %q, want flag key", secrets.OpenCodeGoAPIKey)
	}
	if strings.Contains(output.String(), "Paste OpenCode Go API key") {
		t.Fatalf("output %q prompted for API key", output.String())
	}
}

func TestInitCommandUsesColorForHumanStatus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)

	previous := color.NoColor
	color.NoColor = false
	t.Cleanup(func() { color.NoColor = previous })

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	resetInitOptions()
	initOptions.yes = true

	if err := runInit(cmd, nil); err != nil {
		t.Fatalf("init: %v", err)
	}
	if !strings.Contains(output.String(), "\x1b[") {
		t.Fatalf("output %q missing ANSI color", output.String())
	}
}

func TestNewCommandUsesConfiguredRunner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)
	if err := config.Save(&config.Config{Runner: "direct", Model: "kimi-k2.6"}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}

	resetNewOptions()
	newOptions.dryRun = true
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)

	if err := runNew(cmd, []string{"Design search"}); err != nil {
		t.Fatalf("new dry-run: %v", err)
	}
	if !strings.Contains(output.String(), "runner: direct") {
		t.Fatalf("output %q missing configured direct runner", output.String())
	}
}
