package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
