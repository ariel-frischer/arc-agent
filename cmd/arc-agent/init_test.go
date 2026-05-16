package main

import (
	"bufio"
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/internal/config"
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
	if cfg.Model != "kimi-k2.6" {
		t.Fatalf("model = %q, want kimi-k2.6", cfg.Model)
	}
	if !strings.Contains(output.String(), "Ready") {
		t.Fatalf("output %q missing Ready section", output.String())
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
	if cfg.Model != "kimi-k2.6" {
		t.Fatalf("model = %q, want kimi-k2.6", cfg.Model)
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
	if cfg.Model != "kimi-k2.6" {
		t.Fatalf("model = %q, want kimi-k2.6", cfg.Model)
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
		"    auto    Recommended. arc-agent chooses the fastest working mode for you.\x1b[K\r\n",
		"  > direct  Use API calls. Best with an OpenCode Go key; no local agent CLI needed.\x1b[K\r\n",
		"    agent   Use a local AI CLI app such as OpenCode, Codex, or Claude Code.\x1b[K\r\n",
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
		"  > opencode  Recommended local CLI provider for most users.\x1b[K\r\n",
		"    codex     Use Codex CLI installed on this machine.\x1b[K\r\n",
		"    claude    Use Claude Code CLI installed on this machine.\x1b[K\r\n",
	} {
		if !strings.Contains(got, line) {
			t.Fatalf("output %q missing selector line %q", got, line)
		}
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
