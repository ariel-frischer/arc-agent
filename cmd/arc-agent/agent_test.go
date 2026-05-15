package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/internal/config"
)

func TestAgentRunDryRunUsesConfiguredAgentCommand(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	writeCLIFile(t, filepath.Join(configDir, "arc-agent", "config.yaml"), "agent_command: opencode-wrapper\n")

	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}
	if !strings.HasPrefix(output, "opencode-wrapper run -m opencode/minimax-m2.5-free ") {
		t.Fatalf("output %q missing configured agent command", output)
	}
}

func TestAgentRunDryRunUsesSelectedConfigPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{Model: "custom/model", MaxSteps: 9}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}

	for _, want := range []string{"-m custom/model", "Use at most 9 agent steps"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestAgentRunConfigFlagBeatsEnvironmentPath(t *testing.T) {
	envPath := filepath.Join(t.TempDir(), "env-config.yaml")
	flagPath := filepath.Join(t.TempDir(), "flag-config.yaml")
	if err := config.Save(&config.Config{Model: "env/model"}, envPath); err != nil {
		t.Fatalf("saving env config: %v", err)
	}
	if err := config.Save(&config.Config{Model: "flag/model"}, flagPath); err != nil {
		t.Fatalf("saving flag config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", envPath)
	configPathOverride = flagPath
	t.Cleanup(func() { configPathOverride = "" })

	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}
	if !strings.Contains(output, "-m flag/model") {
		t.Fatalf("output %q missing flag config model", output)
	}
	if strings.Contains(output, "env/model") {
		t.Fatalf("output %q unexpectedly used env config model", output)
	}
}

func TestAgentDoctorUsesConfiguredAgentCommand(t *testing.T) {
	binDir := t.TempDir()
	writeCLIFile(t, filepath.Join(binDir, "opencode-wrapper"), `#!/bin/sh
case "$1" in
  --version) echo "opencode-wrapper 1.2.3" ;;
  models) echo "opencode/minimax-m2.5-free" ;;
  *) exit 2 ;;
esac
`)
	if err := os.Chmod(filepath.Join(binDir, "opencode-wrapper"), 0o755); err != nil {
		t.Fatalf("chmod fake opencode: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	writeCLIFile(t, filepath.Join(configDir, "arc-agent", "config.yaml"), "agent_command: opencode-wrapper\n")

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	if err := runAgentDoctor(cmd, nil); err != nil {
		t.Fatalf("agent doctor: %v", err)
	}
	if !strings.Contains(output.String(), "command: opencode-wrapper") {
		t.Fatalf("output %q missing configured agent command", output.String())
	}
}

func executeAgentRunForTest(args []string) (string, error) {
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	cmd.Flags().AddFlagSet(agentRunCmd.Flags())
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	resetAgentRunOptions()
	flags := agentRunCmd.Flags()
	_ = flags.Parse(args)
	remaining := flags.Args()
	err := runAgentRun(cmd, remaining)
	return output.String(), err
}

func resetAgentRunOptions() {
	agentRunOptions.model = ""
	agentRunOptions.workDir = ""
	agentRunOptions.quiet = true
	agentRunOptions.dryRun = false
	agentRunOptions.maxSteps = 0
	agentRunOptions.timeout = 30 * time.Minute
}
