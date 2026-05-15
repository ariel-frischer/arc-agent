package config

import (
	"os"
	"path/filepath"
	"testing"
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
		AgentPreset:  "opencode",
		AgentCommand: "opencode-wrapper",
		Model:        "opencode/minimax-m2.5-free",
		MaxSteps:     8,
		AgentOutput:  BoolPtr(false),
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
	if got.MaxSteps != orig.MaxSteps {
		t.Errorf("MaxSteps = %d, want %d", got.MaxSteps, orig.MaxSteps)
	}
	if BoolVal(got.AgentOutput, true) {
		t.Error("AgentOutput = true, want false")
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
