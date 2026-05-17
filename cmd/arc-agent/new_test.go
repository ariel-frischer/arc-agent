package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
	"github.com/spf13/cobra"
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
		"agent_permissions: full",
		"agent_read_scope: all",
		"agent_write_scope: all",
		"agent_context_scope: workspace",
		"agent_bash: allow",
		"agent_web: allow",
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

func TestNewCommandDefaultRunnerKeepsAgentModel(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	clearNewCommandDirectAPIKeyEnv(t)
	output, err := executeNewForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}

	for _, want := range []string{
		"runner auto selected agent: OpenCode Go API key not found",
		"runner: agent",
		"model: opencode/minimax-m2.5-free",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandDefaultRunnerUsesDirectWhenAPIKeyIsAvailable(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	clearNewCommandDirectAPIKeyEnv(t)
	t.Setenv("OPENCODE_GO_API_KEY", "test-key")
	output, err := executeNewForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v\n%s", err, output)
	}

	for _, want := range []string{
		"runner auto selected direct: OpenCode Go API key found",
		"runner: direct",
		"model: opencode-go/kimi-k2.6",
		"max_retries: 4",
		"direct: OpenCode Go structured output",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandDirectRunnerFloorsConfiguredRetries(t *testing.T) {
	clearNewCommandDirectAPIKeyEnv(t)
	t.Setenv("OPENCODE_GO_API_KEY", "test-key")
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{MaxRetries: 2}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeNewForTest([]string{
		"--dry-run",
		"--direct",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v\n%s", err, output)
	}
	if !strings.Contains(output, "max_retries: 4") {
		t.Fatalf("output %q missing direct retry floor", output)
	}
}

func TestNewCommandDirectRunnerMaxRetriesFlagCanLowerRetries(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	clearNewCommandDirectAPIKeyEnv(t)
	t.Setenv("OPENCODE_GO_API_KEY", "test-key")

	output, err := executeNewForTest([]string{
		"--dry-run",
		"--direct",
		"--max-retries", "0",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v\n%s", err, output)
	}
	if !strings.Contains(output, "max_retries: 0") {
		t.Fatalf("output %q missing explicit max_retries override", output)
	}
}

func TestNewCommandAutoRunnerFallsBackForUnsupportedDirectModel(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	clearNewCommandDirectAPIKeyEnv(t)
	t.Setenv("OPENCODE_GO_API_KEY", "test-key")
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--model", "opencode/gpt-5.5",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v\n%s", err, output)
	}

	for _, want := range []string{
		"runner auto selected agent: model opencode/gpt-5.5 does not support direct strict JSON schema",
		"runner: agent",
		"model: opencode/gpt-5.5",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandDirectRunnerRejectsUnsupportedModel(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--runner", "direct",
		"--model", "opencode/gpt-5.5",
		"Design chat",
	})
	if err == nil {
		t.Fatalf("expected unsupported direct model error, output:\n%s", output)
	}
	if !strings.Contains(err.Error(), "does not support OpenCode Go response_format json_schema") {
		t.Fatalf("error %q missing unsupported model guidance", err)
	}
}

func TestNewCommandAgenticShorthandSelectsAgentRunner(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("OPENCODE_GO_API_KEY", "test-key")
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--agentic",
		"--agent", "codex",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v\n%s", err, output)
	}
	for _, want := range []string{
		"runner: agent",
		"agent: codex",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandDryRunUsesRepairModelFlag(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--runner", "agent",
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
		"agent: opencode run --dir ",
		"-m generation-model",
		"repair_agent: opencode run --dir ",
		"-m repair-model",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandDryRunSupportsDirectRunner(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--runner", "direct",
		"--model", "kimi-k2.6",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v\n%s", err, output)
	}

	for _, want := range []string{
		"runner: direct",
		"model: kimi-k2.6",
		"direct: OpenCode Go structured output",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestNewCommandDirectShorthandSelectsDefaultDirectModel(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--direct",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v\n%s", err, output)
	}

	for _, want := range []string{
		"runner: direct",
		"model: opencode-go/kimi-k2.6",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestEnsureDirectRunnerAPIKeyPromptsAndSavesSecretsYAML(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("OPENCODE_GO_API_KEY", "")
	t.Setenv("OPENCODE_ZEN_API_KEY", "")
	t.Setenv("OPENCODE_API_KEY", "")
	t.Chdir(t.TempDir())

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	cmd.SetIn(strings.NewReader("pasted-key\n"))

	key, err := ensureDirectRunnerAPIKey(cmd, t.TempDir())
	if err != nil {
		t.Fatalf("ensureDirectRunnerAPIKey() error = %v", err)
	}
	if key != "pasted-key" {
		t.Fatalf("key = %q, want pasted-key", key)
	}
	secretsPath := filepath.Join(configDir, "arc-agent", "secrets.yaml")
	data, err := os.ReadFile(secretsPath)
	if err != nil {
		t.Fatalf("reading secrets: %v", err)
	}
	if !strings.Contains(string(data), "opencode_go_api_key: pasted-key") {
		t.Fatalf("secrets content = %q, want saved key", data)
	}
	info, err := os.Stat(secretsPath)
	if err != nil {
		t.Fatalf("stat secrets: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("secrets mode = %v, want 0600", got)
	}
	if !strings.Contains(output.String(), "Saved OpenCode Go API key to "+secretsPath) {
		t.Fatalf("output %q missing saved path %q", output.String(), secretsPath)
	}
}

func TestEnsureDirectRunnerAPIKeyUsesSavedSecretsYAMLWithoutPrompt(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("OPENCODE_GO_API_KEY", "")
	t.Setenv("OPENCODE_ZEN_API_KEY", "")
	t.Setenv("OPENCODE_API_KEY", "")
	t.Chdir(t.TempDir())
	secretsPath := filepath.Join(configDir, "arc-agent", "secrets.yaml")
	if err := config.SaveSecrets(&config.Secrets{OpenCodeGoAPIKey: "saved-key"}, secretsPath); err != nil {
		t.Fatalf("saving secrets: %v", err)
	}

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	cmd.SetIn(strings.NewReader(""))

	key, err := ensureDirectRunnerAPIKey(cmd, t.TempDir())
	if err != nil {
		t.Fatalf("ensureDirectRunnerAPIKey() error = %v", err)
	}
	if key != "saved-key" {
		t.Fatalf("key = %q, want saved-key", key)
	}
	if output.String() != "" {
		t.Fatalf("output = %q, want no prompt", output.String())
	}
}

func TestNewCommandDryRunJSONPrintsPlan(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--json",
		"--runner", "agent",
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
		ContextScope string `json:"agent_context_scope"`
		Timeout      string `json:"timeout"`
		Stages       []struct {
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
	if plan.Access.Profile != "full" || plan.Access.ReadScope != "all" || plan.Access.WriteScope != "all" || plan.Access.Bash != "allow" || plan.Access.Web != "allow" {
		t.Fatalf("unexpected access policy: %+v", plan.Access)
	}
	if plan.ContextScope != "workspace" {
		t.Fatalf("agent_context_scope = %q, want workspace", plan.ContextScope)
	}
	if len(plan.Stages) == 0 || plan.Stages[0].Name != "manifest" || plan.Stages[0].Artifact != "arc.yaml" {
		t.Fatalf("unexpected first stage: %+v", plan.Stages)
	}
}

func TestNewCommandDryRunJSONShortensLongDefaultWorkspaceSlug(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--json",
		"--runner", "agent",
		"Design a URL shortener like Bitly",
	})
	if err != nil {
		t.Fatalf("new dry-run json: %v\n%s", err, output)
	}

	var plan struct {
		Workspace string `json:"workspace"`
		Slug      string `json:"slug"`
	}
	if err := json.Unmarshal([]byte(output), &plan); err != nil {
		t.Fatalf("json output should decode: %v\n%s", err, output)
	}

	if plan.Slug != "url-shortener-bitly-8811d792" {
		t.Fatalf("slug = %q, want url-shortener-bitly-8811d792", plan.Slug)
	}
	if plan.Workspace != filepath.Join("designs", plan.Slug) {
		t.Fatalf("workspace = %q, want designs/<slug>", plan.Workspace)
	}
}

func TestNewCommandDryRunJSONIncludesCodexProviderMetadata(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--json",
		"--runner", "agent",
		"--agent", "codex",
		"--model", "gpt-5.1-codex",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run json: %v\n%s", err, output)
	}

	var plan struct {
		Agent struct {
			Name    string `json:"name"`
			Command string `json:"command"`
			Model   string `json:"model"`
		} `json:"agent"`
	}
	if err := json.Unmarshal([]byte(output), &plan); err != nil {
		t.Fatalf("json output should decode: %v\n%s", err, output)
	}
	if plan.Agent.Name != "codex" {
		t.Fatalf("agent.name = %q, want codex", plan.Agent.Name)
	}
	if !strings.HasPrefix(plan.Agent.Command, "codex exec ") {
		t.Fatalf("agent.command = %q, want codex exec command", plan.Agent.Command)
	}
	if plan.Agent.Model != "gpt-5.1-codex" {
		t.Fatalf("agent.model = %q, want gpt-5.1-codex", plan.Agent.Model)
	}
}

func TestNewCommandDryRunDefaultsAgentsToFullWorkspaceSandbox(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	tests := map[string]struct {
		args []string
		want []string
	}{
		"claude defaults to full workspace sandbox": {
			args: []string{
				"--dry-run",
				"--runner", "agent",
				"--agent", "claude",
				"Design chat",
			},
			want: []string{
				"agent_permissions: full",
				"agent_read_scope: all",
				"agent_write_scope: all",
				"agent_context_scope: workspace",
				"agent_bash: allow",
				"agent_web: allow",
				"--permission-mode bypassPermissions",
			},
		},
		"explicit permission flag still wins": {
			args: []string{
				"--dry-run",
				"--runner", "agent",
				"--agent", "claude",
				"--agent-permissions", "restricted",
				"Design chat",
			},
			want: []string{
				"agent_permissions: restricted",
				"agent_read_scope: workspace",
				"agent_write_scope: artifact",
				"agent_context_scope: workspace",
				"agent_bash: deny",
				"agent_web: deny",
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			output, err := executeNewForTest(tt.args)
			if err != nil {
				t.Fatalf("new dry-run: %v\n%s", err, output)
			}
			for _, want := range tt.want {
				if !strings.Contains(output, want) {
					t.Fatalf("output %q missing %q", output, want)
				}
			}
		})
	}
}

func TestNewCommandDryRunCodexCommandUsesWorkspace(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	output, err := executeNewForTest([]string{
		"--dry-run",
		"--runner", "agent",
		"--out", "designs/chat",
		"--agent", "codex",
		"--model", "gpt-5.5",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v\n%s", err, output)
	}

	workspace, err := filepath.Abs("designs/chat")
	if err != nil {
		t.Fatalf("resolving workspace: %v", err)
	}
	if !strings.Contains(output, "agent: codex exec -C "+workspace+" -m gpt-5.5") {
		t.Fatalf("output %q missing codex workspace command", output)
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
		"--runner", "agent",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}
	if !strings.Contains(output, "agent: opencode-wrapper run --dir ") || !strings.Contains(output, "-m opencode/minimax-m2.5-free") {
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
	clearNewCommandDirectAPIKeyEnv(t)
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
		AgentPermissions:  "workspace",
		AgentContextScope: "cwd",
		AgentWeb:          "allow",
	}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeNewForTest([]string{
		"--dry-run",
		"--runner", "agent",
		"--agent-permissions", "full",
		"--agent-web", "deny",
		"--agent-context-scope", "workspace",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}

	for _, want := range []string{
		"agent_permissions: full",
		"agent_read_scope: all",
		"agent_write_scope: all",
		"agent_context_scope: workspace",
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

func TestNewCommandUsesConfiguredAgentContextScope(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{AgentContextScope: "cwd"}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeNewForTest([]string{
		"--dry-run",
		"--runner", "agent",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("new dry-run: %v", err)
	}
	if !strings.Contains(output, "agent_context_scope: cwd") {
		t.Fatalf("output %q missing configured context scope", output)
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
	for _, name := range []string{"out", "runner", "direct", "agentic", "agent", "model", "repair-model", "max-steps", "max-retries", "from-stage", "restart", "deep-dives", "render-excalidraw", "agent-output", "quiet", "dry-run", "json", "agent-permissions", "agent-read-scope", "agent-write-scope", "agent-context-scope", "agent-bash", "agent-web"} {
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

func TestNewCommandRunsFullWorkflowWithFakeAgentBinaryAndRepair(t *testing.T) {
	workspace := filepath.Join(t.TempDir(), "bitly")
	fixtures, err := filepath.Abs(filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"))
	if err != nil {
		t.Fatalf("resolving fixtures: %v", err)
	}
	fakeAgent := writeFakeWorkflowAgent(t, fixtures)
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := config.Save(&config.Config{
		AgentCommand:      fakeAgent,
		AgentContextScope: "cwd",
		Model:             "test-model",
		MaxRetries:        1,
	}, configPath); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", configPath)

	output, err := executeNewForTest([]string{
		"--out", workspace,
		"--runner", "agent",
		"--deep-dives",
		"--agent-output=false",
		"--max-steps", "5",
		"Design a URL shortener like Bitly",
	})
	if err != nil {
		t.Fatalf("new workflow: %v\n%s", err, output)
	}

	report, err := arcagent.ValidateWorkspace(workspace)
	if err != nil {
		t.Fatalf("validating workspace: %v", err)
	}
	if !report.Valid() {
		t.Fatalf("workspace invalid: %s", report.Error())
	}
	for _, filename := range []string{
		arcagent.ManifestFilename,
		arcagent.RequirementsFilename,
		arcagent.EntitiesFilename,
		arcagent.APIFilename,
		arcagent.HighLevelDesignFilename,
		arcagent.DeepDivesFilename,
		arcagent.DiagramFilename,
		arcagent.MarkdownFilename,
		arcagent.MermaidFilename,
	} {
		if _, err := os.Stat(filepath.Join(workspace, filename)); err != nil {
			t.Fatalf("expected workflow output %s: %v", filename, err)
		}
	}

	log := readCLIFile(t, filepath.Join(workspace, "fake-agent.log"))
	if got := strings.Count(log, "Write ONLY `01-requirements.yaml`"); got != 2 {
		t.Fatalf("requirements attempts = %d, want initial attempt plus repair\n%s", got, log)
	}
	for _, want := range []string{
		"Write ONLY `02-entities.yaml`",
		"Write ONLY `03-api.yaml`",
		"Write ONLY `04-high-level-design.yaml`",
		"Write ONLY `05-deep-dives.yaml`",
		"Write ONLY `06-diagram.yaml`",
		"Validation errors to fix:",
	} {
		if !strings.Contains(log, want) {
			t.Fatalf("fake agent log missing %q:\n%s", want, log)
		}
	}
	for _, want := range []string{
		"agent: opencode",
		"command: " + fakeAgent,
		"model: test-model",
		"repair_model: test-model",
		"agent_output: false",
		"stages_run: 6",
		"retries: 1",
		"errors: 1",
		"- 05-deep-dives.yaml",
		"- DESIGN.md",
		"- diagram.mmd",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing %q:\n%s", want, output)
		}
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
		"--runner", "agent",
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

func clearNewCommandDirectAPIKeyEnv(t *testing.T) {
	t.Helper()
	t.Setenv("OPENCODE_GO_API_KEY", "")
	t.Setenv("OPENCODE_ZEN_API_KEY", "")
	t.Setenv("OPENCODE_API_KEY", "")
}

func executeNewForTest(args []string) (string, error) {
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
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

func writeFakeWorkflowAgent(t *testing.T, fixtures string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "fake-opencode")
	script := `#!/bin/sh
workdir=""
prompt=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --dir)
      workdir="$2"
      shift 2
      ;;
    *)
      prompt="$1"
      shift
      ;;
  esac
done
if [ -z "$workdir" ]; then
  workdir="$(pwd)"
fi
log="$workdir/fake-agent.log"
printf '%s\n---\n' "$prompt" >> "$log"
write_fixture() {
  cp ` + shellScriptQuote(fixtures) + `/"$1" "$workdir/$1"
}
if printf '%s' "$prompt" | grep -q 'Write ONLY ` + "`" + `01-requirements.yaml` + "`" + `'; then
  count_file="$workdir/.requirements-attempts"
  count=0
  if [ -f "$count_file" ]; then
    count="$(cat "$count_file")"
  fi
  count=$((count + 1))
  printf '%s\n' "$count" > "$count_file"
  if [ "$count" -eq 1 ]; then
    printf 'not: valid: yaml:\n' > "$workdir/01-requirements.yaml"
  else
    write_fixture "01-requirements.yaml"
  fi
elif printf '%s' "$prompt" | grep -q 'Write ONLY ` + "`" + `02-entities.yaml` + "`" + `'; then
  write_fixture "02-entities.yaml"
elif printf '%s' "$prompt" | grep -q 'Write ONLY ` + "`" + `03-api.yaml` + "`" + `'; then
  write_fixture "03-api.yaml"
elif printf '%s' "$prompt" | grep -q 'Write ONLY ` + "`" + `04-high-level-design.yaml` + "`" + `'; then
  write_fixture "04-high-level-design.yaml"
elif printf '%s' "$prompt" | grep -q 'Write ONLY ` + "`" + `05-deep-dives.yaml` + "`" + `'; then
  write_fixture "05-deep-dives.yaml"
elif printf '%s' "$prompt" | grep -q 'Write ONLY ` + "`" + `06-diagram.yaml` + "`" + `'; then
  write_fixture "06-diagram.yaml"
fi
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("writing fake workflow agent: %v", err)
	}
	return path
}

func shellScriptQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}
