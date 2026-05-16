package main

import (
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
	if !strings.Contains(got, "Runner\n") {
		t.Fatalf("output %q missing label line", got)
	}
	for _, line := range []string{"    auto\n", "  > direct\n", "    agent\n"} {
		if !strings.Contains(got, line) {
			t.Fatalf("output %q missing selector line %q", got, line)
		}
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
