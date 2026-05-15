package agent

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestOpenCodeBuildCommandDefaults(t *testing.T) {
	cmd, err := NewOpenCode().BuildCommand(context.Background(), "design a cache", RunOptions{})
	if err != nil {
		t.Fatalf("BuildCommand() error = %v", err)
	}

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
	policy, err := ResolveAccessPolicy(AccessPolicyOptions{
		Profile:    PermissionProfileRestricted,
		Workspace:  "/tmp/example",
		Artifact:   "01-requirements.yaml",
		WriteScope: AccessScopeArtifact,
	})
	if err != nil {
		t.Fatalf("resolving access policy: %v", err)
	}
	cmd, err := NewOpenCode().BuildCommand(context.Background(), "hello", RunOptions{
		Model:        "opencode/big-pickle",
		WorkDir:      "/tmp/example",
		Quiet:        true,
		MaxSteps:     3,
		AccessPolicy: policy,
	})
	if err != nil {
		t.Fatalf("BuildCommand() error = %v", err)
	}

	wantArgs := []string{"opencode", "run", "--dir", "/tmp/example", "-m", "opencode/big-pickle"}
	if !reflect.DeepEqual(cmd.Args[:6], wantArgs) {
		t.Fatalf("args prefix = %#v, want %#v", cmd.Args[:6], wantArgs)
	}
	if cmd.Dir != "/tmp/example" {
		t.Errorf("Dir = %q, want /tmp/example", cmd.Dir)
	}
	if !strings.Contains(cmd.Args[6], "Use at most 3 agent steps") {
		t.Errorf("prompt missing custom step budget: %q", cmd.Args[6])
	}
	if cmd.Stdout != nil || cmd.Stderr != nil {
		t.Fatal("quiet command should not wire stdout or stderr")
	}
	if strings.Join(cmd.Args, " ") == "--dangerously-skip-permissions" || strings.Contains(strings.Join(cmd.Args, " "), "dangerously-skip-permissions") {
		t.Fatalf("command should not skip permissions: %#v", cmd.Args)
	}
	if !envContainsPrefix(cmd.Env, "OPENCODE_CONFIG_CONTENT=") {
		t.Fatalf("OPENCODE_CONFIG_CONTENT missing from env: %#v", cmd.Env)
	}
	if !envContainsPrefix(cmd.Env, "GIT_CEILING_DIRECTORIES=/tmp") {
		t.Fatalf("GIT_CEILING_DIRECTORIES missing from env: %#v", cmd.Env)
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

func envContainsPrefix(env []string, prefix string) bool {
	for _, item := range env {
		if strings.HasPrefix(item, prefix) {
			return true
		}
	}
	return false
}
