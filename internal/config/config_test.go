package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadMissing(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "config.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg == nil {
		t.Fatal("Load() returned nil for missing file")
	}
}

func TestSaveAndLoadSecrets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets.yaml")
	orig := &Secrets{OpenCodeGoAPIKey: "secret-key"}

	if err := SaveSecrets(orig, path); err != nil {
		t.Fatalf("SaveSecrets() error = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat secrets: %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("secrets mode = %v, want 0600", got)
	}

	got, err := LoadSecrets(path)
	if err != nil {
		t.Fatalf("LoadSecrets() error = %v", err)
	}
	if got.OpenCodeGoAPIKey != orig.OpenCodeGoAPIKey {
		t.Fatalf("OpenCodeGoAPIKey = %q, want %q", got.OpenCodeGoAPIKey, orig.OpenCodeGoAPIKey)
	}
}

func TestLoadSecretsMissing(t *testing.T) {
	got, err := LoadSecrets(filepath.Join(t.TempDir(), "secrets.yaml"))
	if err != nil {
		t.Fatalf("LoadSecrets() error = %v", err)
	}
	if got == nil {
		t.Fatal("LoadSecrets() returned nil for missing file")
	}
	if got.OpenCodeGoAPIKey != "" {
		t.Fatalf("OpenCodeGoAPIKey = %q, want empty", got.OpenCodeGoAPIKey)
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	orig := &Config{
		Agent:                      "codex",
		AgentPreset:                "opencode",
		AgentCommand:               "opencode-wrapper",
		Model:                      "opencode/minimax-m2.5-free",
		RepairModel:                "opencode/repair-model",
		MaxSteps:                   50,
		MaxRetries:                 3,
		WorkDir:                    "/tmp/arc-agent-work",
		Timeout:                    45 * time.Minute,
		DeepDives:                  true,
		OutputDir:                  "custom-designs",
		NewRenderExcalidraw:        true,
		AgentOutput:                BoolPtr(false),
		AgentPermissions:           "workspace",
		AgentReadScope:             "repo",
		AgentWriteScope:            "workspace",
		AgentContextScope:          "cwd",
		AgentBash:                  "ask",
		AgentWeb:                   "deny",
		DirectThinking:             DirectThinkingEnabled,
		DirectThinkingBudgetTokens: 1024,
		Cclean:                     CcleanConfig{Verbose: true, LineNumbers: true, Style: CcleanStyleCompact},
		CodexOutput:                CodexOutputConfig{Mode: CodexOutputModeFull, MaxLinesPerMessage: 12, Color: BoolPtr(false)},
		RenderFormats:              []string{"markdown", "mermaid", "excalidraw"},
		ExcalidrawTheme:            "dark",
		ExcalidrawExporter:         "excalirender",
		ExcalidrawExportCommand:    "/usr/local/bin/excalirender",
		ExcalidrawExportScale:      3,
	}

	if err := Save(orig, path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.AgentPreset != orig.AgentPreset {
		t.Errorf("AgentPreset = %q, want %q", got.AgentPreset, orig.AgentPreset)
	}
	if got.Agent != orig.Agent {
		t.Errorf("Agent = %q, want %q", got.Agent, orig.Agent)
	}
	if got.AgentCommand != orig.AgentCommand {
		t.Errorf("AgentCommand = %q, want %q", got.AgentCommand, orig.AgentCommand)
	}
	if got.Model != orig.Model {
		t.Errorf("Model = %q, want %q", got.Model, orig.Model)
	}
	if got.RepairModel != orig.RepairModel {
		t.Errorf("RepairModel = %q, want %q", got.RepairModel, orig.RepairModel)
	}
	if got.MaxSteps != orig.MaxSteps {
		t.Errorf("MaxSteps = %d, want %d", got.MaxSteps, orig.MaxSteps)
	}
	if got.MaxRetries != orig.MaxRetries {
		t.Errorf("MaxRetries = %d, want %d", got.MaxRetries, orig.MaxRetries)
	}
	if got.WorkDir != orig.WorkDir {
		t.Errorf("WorkDir = %q, want %q", got.WorkDir, orig.WorkDir)
	}
	if got.Timeout != orig.Timeout {
		t.Errorf("Timeout = %s, want %s", got.Timeout, orig.Timeout)
	}
	if got.DeepDives != orig.DeepDives {
		t.Errorf("DeepDives = %v, want %v", got.DeepDives, orig.DeepDives)
	}
	if got.OutputDir != orig.OutputDir {
		t.Errorf("OutputDir = %q, want %q", got.OutputDir, orig.OutputDir)
	}
	if got.NewRenderExcalidraw != orig.NewRenderExcalidraw {
		t.Errorf("NewRenderExcalidraw = %v, want %v", got.NewRenderExcalidraw, orig.NewRenderExcalidraw)
	}
	if BoolVal(got.AgentOutput, true) {
		t.Error("AgentOutput = true, want false")
	}
	if got.AgentPermissions != orig.AgentPermissions {
		t.Errorf("AgentPermissions = %q, want %q", got.AgentPermissions, orig.AgentPermissions)
	}
	if got.AgentReadScope != orig.AgentReadScope {
		t.Errorf("AgentReadScope = %q, want %q", got.AgentReadScope, orig.AgentReadScope)
	}
	if got.AgentWriteScope != orig.AgentWriteScope {
		t.Errorf("AgentWriteScope = %q, want %q", got.AgentWriteScope, orig.AgentWriteScope)
	}
	if got.AgentContextScope != orig.AgentContextScope {
		t.Errorf("AgentContextScope = %q, want %q", got.AgentContextScope, orig.AgentContextScope)
	}
	if got.AgentBash != orig.AgentBash {
		t.Errorf("AgentBash = %q, want %q", got.AgentBash, orig.AgentBash)
	}
	if got.AgentWeb != orig.AgentWeb {
		t.Errorf("AgentWeb = %q, want %q", got.AgentWeb, orig.AgentWeb)
	}
	if got.DirectThinking != orig.DirectThinking {
		t.Errorf("DirectThinking = %q, want %q", got.DirectThinking, orig.DirectThinking)
	}
	if got.DirectThinkingBudgetTokens != orig.DirectThinkingBudgetTokens {
		t.Errorf("DirectThinkingBudgetTokens = %d, want %d", got.DirectThinkingBudgetTokens, orig.DirectThinkingBudgetTokens)
	}
	if got.Cclean != orig.Cclean {
		t.Errorf("Cclean = %+v, want %+v", got.Cclean, orig.Cclean)
	}
	if got.CodexOutput.Mode != orig.CodexOutput.Mode {
		t.Errorf("CodexOutput.Mode = %q, want %q", got.CodexOutput.Mode, orig.CodexOutput.Mode)
	}
	if got.CodexOutput.MaxLinesPerMessage != orig.CodexOutput.MaxLinesPerMessage {
		t.Errorf("CodexOutput.MaxLinesPerMessage = %d, want %d", got.CodexOutput.MaxLinesPerMessage, orig.CodexOutput.MaxLinesPerMessage)
	}
	if BoolVal(got.CodexOutput.Color, true) {
		t.Error("CodexOutput.Color = true, want false")
	}
	if strings.Join(got.RenderFormats, ",") != strings.Join(orig.RenderFormats, ",") {
		t.Errorf("RenderFormats = %v, want %v", got.RenderFormats, orig.RenderFormats)
	}
	if got.ExcalidrawTheme != orig.ExcalidrawTheme {
		t.Errorf("ExcalidrawTheme = %q, want %q", got.ExcalidrawTheme, orig.ExcalidrawTheme)
	}
	if got.ExcalidrawExporter != orig.ExcalidrawExporter {
		t.Errorf("ExcalidrawExporter = %q, want %q", got.ExcalidrawExporter, orig.ExcalidrawExporter)
	}
	if got.ExcalidrawExportCommand != orig.ExcalidrawExportCommand {
		t.Errorf("ExcalidrawExportCommand = %q, want %q", got.ExcalidrawExportCommand, orig.ExcalidrawExportCommand)
	}
	if got.ExcalidrawExportScale != orig.ExcalidrawExportScale {
		t.Errorf("ExcalidrawExportScale = %d, want %d", got.ExcalidrawExportScale, orig.ExcalidrawExportScale)
	}
}

func TestLoadCcleanFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte("cclean:\n  verbose: true\n  line_numbers: true\n  style: minimal\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !got.Cclean.Verbose {
		t.Error("Cclean.Verbose = false, want true")
	}
	if !got.Cclean.LineNumbers {
		t.Error("Cclean.LineNumbers = false, want true")
	}
	if got.Cclean.Style != CcleanStyleMinimal {
		t.Errorf("Cclean.Style = %q, want minimal", got.Cclean.Style)
	}
}

func TestLoadRejectsInvalidCcleanStyle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("cclean:\n  style: noisy\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "cclean.style") {
		t.Fatalf("Load() error = %v, want cclean.style validation", err)
	}
}

func TestLoadCodexOutputFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte("codex_output:\n  mode: full\n  max_lines_per_message: 8\n  color: false\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.CodexOutput.Mode != CodexOutputModeFull {
		t.Errorf("CodexOutput.Mode = %q, want full", got.CodexOutput.Mode)
	}
	if got.CodexOutput.MaxLinesPerMessage != 8 {
		t.Errorf("CodexOutput.MaxLinesPerMessage = %d, want 8", got.CodexOutput.MaxLinesPerMessage)
	}
	if BoolVal(got.CodexOutput.Color, true) {
		t.Error("CodexOutput.Color = true, want false")
	}
}

func TestLoadAgentFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("agent: claude\nagent_preset: opencode\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Agent != "claude" {
		t.Fatalf("Agent = %q, want claude", got.Agent)
	}
	if got.AgentPreset != "opencode" {
		t.Fatalf("AgentPreset = %q, want opencode", got.AgentPreset)
	}
}

func TestLoadWorkDirAndTimeoutFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("workdir: /tmp/agent-work\ntimeout: 45m\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.WorkDir != "/tmp/agent-work" {
		t.Errorf("WorkDir = %q, want /tmp/agent-work", got.WorkDir)
	}
	if got.Timeout != 45*time.Minute {
		t.Errorf("Timeout = %s, want 45m", got.Timeout)
	}
}

func TestLoadDirectThinkingFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("direct_thinking: enabled\ndirect_thinking_budget_tokens: 1024\n"), 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("loading config: %v", err)
	}
	if got.DirectThinking != DirectThinkingEnabled {
		t.Fatalf("DirectThinking = %q, want %q", got.DirectThinking, DirectThinkingEnabled)
	}
	if got.DirectThinkingBudgetTokens != 1024 {
		t.Fatalf("DirectThinkingBudgetTokens = %d, want 1024", got.DirectThinkingBudgetTokens)
	}
}

func TestLoadInvalidDirectThinkingFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("direct_thinking: maybe\n"), 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected invalid direct_thinking error")
	}
	if !strings.Contains(err.Error(), "direct_thinking") {
		t.Fatalf("error %q missing direct_thinking", err)
	}
}

func TestLoadInvalidDirectThinkingBudgetFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("direct_thinking_budget_tokens: 256\n"), 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected invalid direct_thinking_budget_tokens error")
	}
	if !strings.Contains(err.Error(), "direct_thinking_budget_tokens") {
		t.Fatalf("error %q missing direct_thinking_budget_tokens", err)
	}
}

func TestLoadRenderFormatsFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("render_formats:\n  - markdown\n  - mermaid\n  - excalidraw\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if strings.Join(got.RenderFormats, ",") != "markdown,mermaid,excalidraw" {
		t.Errorf("RenderFormats = %v", got.RenderFormats)
	}
}

func TestLoadExcalidrawThemeFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("excalidraw_theme: dark\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.ExcalidrawTheme != "dark" {
		t.Errorf("ExcalidrawTheme = %q, want dark", got.ExcalidrawTheme)
	}
}

func TestLoadExcalidrawExportOptionsFromYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte("excalidraw_exporter: excalirender\nexcalidraw_export_command: /opt/bin/excalirender\nexcalidraw_export_scale: 3\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.ExcalidrawExporter != "excalirender" {
		t.Errorf("ExcalidrawExporter = %q, want excalirender", got.ExcalidrawExporter)
	}
	if got.ExcalidrawExportCommand != "/opt/bin/excalirender" {
		t.Errorf("ExcalidrawExportCommand = %q, want /opt/bin/excalirender", got.ExcalidrawExportCommand)
	}
	if got.ExcalidrawExportScale != 3 {
		t.Errorf("ExcalidrawExportScale = %d, want 3", got.ExcalidrawExportScale)
	}
}

func TestLoadWorkflowDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte("timeout: 45m\nmax_retries: 4\ndeep_dives: true\noutput_dir: configured-designs\nnew_render_excalidraw: true\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.Timeout != 45*time.Minute {
		t.Errorf("Timeout = %s, want 45m", got.Timeout)
	}
	if got.MaxRetries != 4 {
		t.Errorf("MaxRetries = %d, want 4", got.MaxRetries)
	}
	if !got.DeepDives {
		t.Error("DeepDives = false, want true")
	}
	if got.OutputDir != "configured-designs" {
		t.Errorf("OutputDir = %q, want configured-designs", got.OutputDir)
	}
	if !got.NewRenderExcalidraw {
		t.Error("NewRenderExcalidraw = false, want true")
	}
}

func TestLoadAgentCommandFromEnv(t *testing.T) {
	t.Setenv("ARC_AGENT_COMMAND", " env-opencode ")
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("agent_command: config-opencode\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.AgentCommand != "env-opencode" {
		t.Errorf("AgentCommand = %q, want env-opencode", got.AgentCommand)
	}
}

func TestLoadWorkDirAndTimeoutFromEnv(t *testing.T) {
	t.Setenv("ARC_AGENT_WORKDIR", " /tmp/env-work ")
	t.Setenv("ARC_AGENT_TIMEOUT", " 12m ")
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("workdir: /tmp/config-work\ntimeout: 45m\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.WorkDir != "/tmp/env-work" {
		t.Errorf("WorkDir = %q, want /tmp/env-work", got.WorkDir)
	}
	if got.Timeout != 12*time.Minute {
		t.Errorf("Timeout = %s, want 12m", got.Timeout)
	}
}

func TestLoadAgentAccessFromEnv(t *testing.T) {
	t.Setenv("ARC_AGENT_PERMISSIONS", " full ")
	t.Setenv("ARC_AGENT_READ_SCOPE", " all ")
	t.Setenv("ARC_AGENT_WRITE_SCOPE", " repo ")
	t.Setenv("ARC_AGENT_CONTEXT_SCOPE", " cwd ")
	t.Setenv("ARC_AGENT_BASH", " allow ")
	t.Setenv("ARC_AGENT_WEB", " deny ")

	got, err := Load(filepath.Join(t.TempDir(), "config.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.AgentPermissions != "full" || got.AgentReadScope != "all" || got.AgentWriteScope != "repo" || got.AgentContextScope != "cwd" || got.AgentBash != "allow" || got.AgentWeb != "deny" {
		t.Fatalf("unexpected agent access config: %+v", got)
	}
}

func TestLoadInvalidTimeoutFromEnv(t *testing.T) {
	t.Setenv("ARC_AGENT_TIMEOUT", "not-a-duration")

	_, err := Load(filepath.Join(t.TempDir(), "config.yaml"))
	if err == nil {
		t.Fatal("Load() expected error for invalid ARC_AGENT_TIMEOUT")
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(":::invalid yaml"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() expected error for invalid YAML")
	}
}

func TestPathUsesDefaultWhenNoOverride(t *testing.T) {
	t.Setenv("ARC_AGENT_CONFIG", "")

	if got := Path(""); got != DefaultPath() {
		t.Fatalf("Path() = %q, want %q", got, DefaultPath())
	}
}

func TestPathUsesEnvironmentOverride(t *testing.T) {
	want := filepath.Join(t.TempDir(), "custom.yaml")
	t.Setenv("ARC_AGENT_CONFIG", want)

	if got := Path(""); got != want {
		t.Fatalf("Path() = %q, want %q", got, want)
	}
}

func TestPathFlagOverrideBeatsEnvironment(t *testing.T) {
	envPath := filepath.Join(t.TempDir(), "env.yaml")
	flagPath := filepath.Join(t.TempDir(), "flag.yaml")
	t.Setenv("ARC_AGENT_CONFIG", envPath)

	if got := Path(flagPath); got != flagPath {
		t.Fatalf("Path() = %q, want %q", got, flagPath)
	}
}

func TestBoolVal(t *testing.T) {
	tests := map[string]struct {
		ptr      *bool
		fallback bool
		want     bool
	}{
		"nil uses fallback true":  {ptr: nil, fallback: true, want: true},
		"nil uses fallback false": {ptr: nil, fallback: false, want: false},
		"ptr true":                {ptr: BoolPtr(true), fallback: false, want: true},
		"ptr false":               {ptr: BoolPtr(false), fallback: true, want: false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := BoolVal(tt.ptr, tt.fallback); got != tt.want {
				t.Errorf("BoolVal() = %v, want %v", got, tt.want)
			}
		})
	}
}
