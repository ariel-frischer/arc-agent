package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestNewCommandDryRunPrintsPlan(t *testing.T) {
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

func TestNewCommandIncludesDeepDivesWhenRequested(t *testing.T) {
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

func TestNewCommandRejectsInvalidInput(t *testing.T) {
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
	for _, name := range []string{"out", "model", "max-steps", "max-retries", "from-stage", "restart", "deep-dives", "agent-output", "dry-run"} {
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
