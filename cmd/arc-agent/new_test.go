package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/internal/config"
)

func TestNewCommandDryRunPrintsPlan(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--out", "designs/chat",
		"--model", "test-model",
		"--max-steps", "5",
		"--max-retries", "2",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}

	for _, want := range []string{
		"workspace: designs/chat",
		"model: test-model",
		"max_steps: 5",
		"max_retries: 2",
		"requirements -> 01-requirements.yaml",
		"diagram -> 06-diagram.yaml",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
	if strings.Contains(output, "deep-dives -> 05-deep-dives.yaml") {
		t.Fatalf("default dry-run should not include deep dives: %q", output)
	}
}

func TestNewCommandDryRunUsesRepairModelFlag(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--model", "generation-model",
		"--repair-model", "repair-model",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}

	for _, want := range []string{
		"model: generation-model",
		"repair_model: repair-model",
		"agent: opencode run -m generation-model",
		"repair_agent: opencode run -m repair-model",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandDryRunUsesConfiguredAgentCommand(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	writeCLIFile(t, filepath.Join(configDir, "arc-agent", "config.yaml"), "agent_command: opencode-wrapper\n")

	output, err := executeNewForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}
	if !strings.Contains(output, "agent: opencode-wrapper run -m opencode/minimax-m2.5-free") {
		t.Fatalf("output %q missing configured agent command", output)
	}
}

func TestNewCommandIncludesDeepDivesWhenRequested(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--deep-dives",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}
	if !strings.Contains(output, "deep-dives -> 05-deep-dives.yaml") {
		t.Fatalf("output %q missing deep-dives stage", output)
	}
}

func TestNewCommandDryRunUsesConfiguredWorkflowDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{
		MaxRetries: 4,
		Timeout:    45 * time.Minute,
		DeepDives:  true,
		OutputDir:  "configured-designs",
	}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeNewForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}

	for _, want := range []string{
		"workspace: configured-designs/design-chat",
		"max_retries: 4",
		"timeout: 45m0s",
		"deep-dives -> 05-deep-dives.yaml",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandFlagsOverrideConfiguredWorkflowDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{
		MaxRetries: 4,
		Timeout:    45 * time.Minute,
		DeepDives:  true,
		OutputDir:  "configured-designs",
	}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeNewForTest([]string{
		"--dry-run",
		"--out", "flag-designs/chat",
		"--max-retries", "0",
		"--timeout", "12m",
		"--deep-dives=false",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}

	for _, want := range []string{
		"workspace: flag-designs/chat",
		"max_retries: 0",
		"timeout: 12m0s",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
	if strings.Contains(output, "deep-dives -> 05-deep-dives.yaml") {
		t.Fatalf("output %q should not include deep-dives stage", output)
	}
}

func TestNewCommandRejectsInvalidInput(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	tests := map[string]struct {
		args []string
		want string
	}{
		"blank prompt": {
			args: []string{"--dry-run", "   "},
			want: "prompt is required",
		},
		"unknown stage": {
			args: []string{"--dry-run", "--from-stage", "missing", "Design chat"},
			want: "unknown stage",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			output, err := executeNewForTest(tt.args)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(output+err.Error(), tt.want) {
				t.Fatalf("output %q and error %q missing %q", output, err, tt.want)
			}
		})
	}
}

func TestNewCommandRegistersExpectedFlags(t *testing.T) {
	for _, name := range []string{"out", "model", "repair-model", "max-steps", "max-retries", "from-stage", "restart", "deep-dives", "agent-output", "dry-run"} {
		if flag := newCmd.Flags().Lookup(name); flag == nil {
			t.Fatalf("missing --%s flag", name)
		}
	}
}

func TestNewCommandShowsUsageForInvocationErrors(t *testing.T) {
	if newCmd.SilenceUsage {
		t.Fatal("new command should allow usage for argument and flag errors")
	}
}

func TestRunNewSuppressesUsageForRuntimeErrors(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cmd := &cobra.Command{}
	resetNewOptions()

	err := runNew(cmd, []string{"   "})
	if err == nil {
		t.Fatal("expected prompt validation error")
	}
	if !cmd.SilenceUsage {
		t.Fatal("runNew should suppress usage for workflow/runtime errors")
	}
}

func TestNewCommandPreservesAgentCommands(t *testing.T) {
	for _, args := range [][]string{{"agent", "doctor"}, {"agent", "run"}, {"new"}} {
		cmd, _, err := rootCmd.Find(args)
		if err != nil {
			t.Fatalf("finding %v: %v", args, err)
		}
		if cmd == nil {
			t.Fatalf("expected command for %v", args)
		}
	}
}

func TestNewCommandUsesOutputDirectory(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--out", filepath.Join(dir, "workspace"),
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}
	if !strings.Contains(output, filepath.Join(dir, "workspace")) {
		t.Fatalf("output %q missing workspace", output)
	}
}

func TestNewCommandDryRunUsesSelectedConfigPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{Model: "custom/model", RepairModel: "custom/repair-model", MaxSteps: 11}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeNewForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}

	for _, want := range []string{"model: custom/model", "repair_model: custom/repair-model", "max_steps: 11"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func executeNewForTest(args []string) (string, error) {
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.Flags().AddFlagSet(newCmd.Flags())
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	resetNewOptions()
	flags := newCmd.Flags()
	_ = flags.Parse(args)
	remaining := flags.Args()
	err := runNew(cmd, remaining)
	return output.String(), err
}
