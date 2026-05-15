package main

import (
	"bytes"
	"encoding/json"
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
		"agent_permissions: restricted",
		"agent_read_scope: workspace",
		"agent_write_scope: artifact",
		"agent_bash: deny",
		"agent_web: deny",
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

func TestNewCommandDryRunJSONPrintsPlan(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--json",
		"--out", "designs/chat",
		"--model", "test-model",
		"--repair-model", "repair-model",
		"--max-steps", "5",
		"--max-retries", "2",
		"--timeout", "12m",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run json: %v\n%s", err, output)
	}

	var plan struct {
		Prompt           string `json:"prompt"`
		Workspace        string `json:"workspace"`
		Slug             string `json:"slug"`
		Model            string `json:"model"`
		RepairModel      string `json:"repair_model"`
		MaxSteps         int    `json:"max_steps"`
		MaxRetries       int    `json:"max_retries"`
		RenderExcalidraw bool   `json:"render_excalidraw"`
		Access           struct {
			Profile    string `json:"profile"`
			ReadScope  string `json:"read_scope"`
			WriteScope string `json:"write_scope"`
			Bash       string `json:"bash"`
			Web        string `json:"web"`
		} `json:"access_policy"`
		Timeout string `json:"timeout"`
		Stages  []struct {
			Name           string   `json:"name"`
			Artifact       string   `json:"artifact"`
			Dependencies   []string `json:"dependencies,omitempty"`
			AgentGenerated bool     `json:"agent_generated"`
		} `json:"stages"`
	}
	if err := json.Unmarshal([]byte(output), &plan); err != nil {
		t.Fatalf("json output should decode: %v\n%s", err, output)
	}
	if plan.Prompt != "Design chat" || plan.Workspace != "designs/chat" || plan.Slug != "design-chat" {
		t.Fatalf("unexpected plan identity: %+v", plan)
	}
	if plan.Model != "test-model" || plan.RepairModel != "repair-model" {
		t.Fatalf("unexpected models: %+v", plan)
	}
	if plan.MaxSteps != 5 || plan.MaxRetries != 2 || plan.Timeout != "12m0s" {
		t.Fatalf("unexpected execution settings: %+v", plan)
	}
	if plan.RenderExcalidraw {
		t.Fatalf("RenderExcalidraw = true, want false by default")
	}
	if plan.Access.Profile != "restricted" || plan.Access.ReadScope != "workspace" || plan.Access.WriteScope != "artifact" || plan.Access.Bash != "deny" || plan.Access.Web != "deny" {
		t.Fatalf("unexpected access policy: %+v", plan.Access)
	}
	if len(plan.Stages) == 0 || plan.Stages[0].Name != "manifest" || plan.Stages[0].Artifact != "arc.yaml" {
		t.Fatalf("unexpected first stage: %+v", plan.Stages)
	}
}

func TestNewCommandDryRunReportsAgentOutputFlag(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	tests := map[string]struct {
		args []string
		want string
	}{
		"default streams agent output": {
			args: []string{"--dry-run", "Design chat"},
			want: "agent_output: true",
		},
		"agent output flag can disable streaming": {
			args: []string{"--dry-run", "--agent-output=false", "Design chat"},
			want: "agent_output: false",
		},
		"quiet disables streaming": {
			args: []string{"--dry-run", "--quiet", "Design chat"},
			want: "agent_output: false",
		},
		"explicit agent output wins over quiet": {
			args: []string{"--dry-run", "--quiet", "--agent-output=true", "Design chat"},
			want: "agent_output: true",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			output, err := executeNewForTest(tt.args)
			if err != nil {
				t.Fatalf("new dry-run: %v", err)
			}
			if !strings.Contains(output, tt.want) {
				t.Fatalf("output %q missing %q", output, tt.want)
			}
		})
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
		MaxRetries:          4,
		Timeout:             45 * time.Minute,
		DeepDives:           true,
		OutputDir:           "configured-designs",
		NewRenderExcalidraw: true,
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
		"render_excalidraw: true",
		"deep-dives -> 05-deep-dives.yaml",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandPermissionFlagsOverrideConfiguredDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{
		AgentPermissions: "workspace",
		AgentWeb:         "allow",
	}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeNewForTest([]string{
		"--dry-run",
		"--agent-permissions", "full",
		"--agent-web", "deny",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}

	for _, want := range []string{
		"agent_permissions: full",
		"agent_read_scope: all",
		"agent_write_scope: all",
		"agent_bash: allow",
		"agent_web: deny",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandFlagsOverrideConfiguredWorkflowDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{
		MaxRetries:          4,
		Timeout:             45 * time.Minute,
		DeepDives:           true,
		OutputDir:           "configured-designs",
		NewRenderExcalidraw: true,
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
		"--render-excalidraw=false",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}

	for _, want := range []string{
		"workspace: flag-designs/chat",
		"max_retries: 0",
		"timeout: 12m0s",
		"render_excalidraw: false",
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
	for _, name := range []string{"out", "model", "repair-model", "max-steps", "max-retries", "from-stage", "restart", "deep-dives", "render-excalidraw", "agent-output", "quiet", "dry-run", "json", "agent-permissions", "agent-read-scope", "agent-write-scope", "agent-bash", "agent-web"} {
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
	if err := flags.Parse(args); err != nil {
		return output.String(), err
	}
	remaining := flags.Args()
	err := runNew(cmd, remaining)
	return output.String(), err
}
