package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/spf13/cobra"
)

func TestConfigPathCommandUsesSelectedConfigPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	if err := runConfigPath(cmd, nil); err != nil {
		t.Fatalf("config path: %v", err)
	}

	got := strings.TrimSpace(output.String())
	if got != path {
		t.Fatalf("config path = %q, want %q", got, path)
	}
}

func TestConfigShowCommandUsesSelectedConfigPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)
	if err := os.WriteFile(path, []byte("model: custom/model\nmax_steps: 13\n"), 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)

	if err := runConfigShow(cmd, nil); err != nil {
		t.Fatalf("config show: %v", err)
	}
	if !strings.Contains(output.String(), "custom/model") {
		t.Fatalf("output %q missing custom config value", output.String())
	}
}

func TestConfigInitCommandUsesSelectedConfigPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "custom-config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	resetConfigOptions()

	if err := runConfigInit(cmd, nil); err != nil {
		t.Fatalf("config init: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected config at selected path: %v", err)
	}
}

func TestConfigSetCommandWritesConfigValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)

	if err := runConfigSet(cmd, []string{"model", "kimi-k2.6"}); err != nil {
		t.Fatalf("config set: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("loading config: %v", err)
	}
	if cfg.Model != "kimi-k2.6" {
		t.Fatalf("model = %q, want kimi-k2.6", cfg.Model)
	}
	if !strings.Contains(output.String(), "Set model = kimi-k2.6") {
		t.Fatalf("output %q missing set confirmation", output.String())
	}
}

func TestConfigSetCommandWritesOpenCodeGoAPIKeyToSecrets(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)

	if err := runConfigSet(cmd, []string{"opencode_go_api_key", "secret-key"}); err != nil {
		t.Fatalf("config set secret: %v", err)
	}

	secretsPath := filepath.Join(configDir, "arc-agent", "secrets.yaml")
	secrets, err := config.LoadSecrets(secretsPath)
	if err != nil {
		t.Fatalf("loading secrets: %v", err)
	}
	if secrets.OpenCodeGoAPIKey != "secret-key" {
		t.Fatalf("OpenCodeGoAPIKey = %q, want secret-key", secrets.OpenCodeGoAPIKey)
	}
	info, err := os.Stat(secretsPath)
	if err != nil {
		t.Fatalf("stat secrets: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("secrets mode = %v, want 0600", got)
	}
	if !strings.Contains(output.String(), "Set opencode_go_api_key in "+secretsPath) {
		t.Fatalf("output %q missing secret confirmation", output.String())
	}
}

func TestConfigGetCommandReadsConfigValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)
	if err := config.Save(&config.Config{Model: "custom/model"}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)

	if err := runConfigGet(cmd, []string{"model"}); err != nil {
		t.Fatalf("config get: %v", err)
	}
	if strings.TrimSpace(output.String()) != "model: custom/model" {
		t.Fatalf("output = %q, want model value", output.String())
	}
}

func TestConfigToggleCommandFlipsBooleanConfigValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("ARC_AGENT_CONFIG", path)
	if err := config.Save(&config.Config{DeepDives: true}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)

	if err := runConfigToggle(cmd, []string{"deep_dives"}); err != nil {
		t.Fatalf("config toggle: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("loading config: %v", err)
	}
	if cfg.DeepDives {
		t.Fatal("DeepDives = true, want false")
	}
	if !strings.Contains(output.String(), "Set deep_dives = false") {
		t.Fatalf("output %q missing toggle confirmation", output.String())
	}
}

func TestConfigKeysCommandListsKnownKeys(t *testing.T) {
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)

	if err := runConfigKeys(cmd, nil); err != nil {
		t.Fatalf("config keys: %v", err)
	}

	for _, want := range []string{"model", "max_steps", "direct_thinking", "opencode_go_api_key"} {
		if !strings.Contains(output.String(), want) {
			t.Fatalf("output %q missing key %q", output.String(), want)
		}
	}
}
