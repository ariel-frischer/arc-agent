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

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	orig := &Config{
		AgentPreset:   "opencode",
		AgentCommand:  "opencode-wrapper",
		Model:         "opencode/minimax-m2.5-free",
		RepairModel:   "opencode/repair-model",
		MaxSteps:      50,
		MaxRetries:    3,
		WorkDir:       "/tmp/arc-agent-work",
		Timeout:       45 * time.Minute,
		DeepDives:     true,
		OutputDir:     "custom-designs",
		AgentOutput:   BoolPtr(false),
		RenderFormats: []string{"markdown", "mermaid", "excalidraw"},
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
	if BoolVal(got.AgentOutput, true) {
		t.Error("AgentOutput = true, want false")
	}
	if strings.Join(got.RenderFormats, ",") != strings.Join(orig.RenderFormats, ",") {
		t.Errorf("RenderFormats = %v, want %v", got.RenderFormats, orig.RenderFormats)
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

func TestLoadWorkflowDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte("timeout: 45m\nmax_retries: 4\ndeep_dives: true\noutput_dir: configured-designs\n")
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
