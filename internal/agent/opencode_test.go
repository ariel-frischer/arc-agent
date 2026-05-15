package agent

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestOpenCodeBuildCommandDefaults(t *testing.T) {
	cmd := NewOpenCode().BuildCommand(context.Background(), "design a cache", RunOptions{})

	wantArgs := []string{"opencode", "run", "-m", DefaultModel}
	if !reflect.DeepEqual(cmd.Args[:4], wantArgs) {
		t.Fatalf("args prefix = %#v, want %#v", cmd.Args[:4], wantArgs)
	}
	if !strings.Contains(cmd.Args[4], "design a cache") {
		t.Errorf("prompt missing original text: %q", cmd.Args[4])
	}
	if !strings.Contains(cmd.Args[4], "Use at most 50 agent steps") {
		t.Errorf("prompt missing default step budget: %q", cmd.Args[4])
	}
	if cmd.Stdout == nil || cmd.Stderr == nil {
		t.Fatal("default command should stream stdout and stderr")
	}
}

func TestOpenCodeBuildCommandOptions(t *testing.T) {
	cmd := NewOpenCode().BuildCommand(context.Background(), "hello", RunOptions{
		Model:    "opencode/big-pickle",
		WorkDir:  "/tmp/example",
		Quiet:    true,
		MaxSteps: 3,
	})

	wantArgs := []string{"opencode", "run", "-m", "opencode/big-pickle"}
	if !reflect.DeepEqual(cmd.Args[:4], wantArgs) {
		t.Fatalf("args prefix = %#v, want %#v", cmd.Args[:4], wantArgs)
	}
	if cmd.Dir != "/tmp/example" {
		t.Errorf("Dir = %q, want /tmp/example", cmd.Dir)
	}
	if !strings.Contains(cmd.Args[4], "Use at most 3 agent steps") {
		t.Errorf("prompt missing custom step budget: %q", cmd.Args[4])
	}
	if cmd.Stdout != nil || cmd.Stderr != nil {
		t.Fatal("quiet command should not wire stdout or stderr")
	}
}

func TestEffectiveModel(t *testing.T) {
	if got := EffectiveModel(""); got != DefaultModel {
		t.Errorf("EffectiveModel empty = %q, want %q", got, DefaultModel)
	}
	if got := EffectiveModel(" opencode/big-pickle "); got != "opencode/big-pickle" {
		t.Errorf("EffectiveModel trims = %q", got)
	}
}

func TestEffectiveCommand(t *testing.T) {
	if got := EffectiveCommand(""); got != DefaultCommand {
		t.Errorf("EffectiveCommand empty = %q, want %q", got, DefaultCommand)
	}
	if got := EffectiveCommand(" opencode-wrapper "); got != "opencode-wrapper" {
		t.Errorf("EffectiveCommand trims = %q", got)
	}
}
