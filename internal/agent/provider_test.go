package agent

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSupportedNamesListsProviders(t *testing.T) {
	got := SupportedNames()
	for _, want := range []Name{NameOpenCode, NameCodex, NameClaude} {
		if !slices.Contains(got, want) {
			t.Fatalf("SupportedNames() = %v, missing %s", got, want)
		}
	}
}

func TestProviderBuildCommandShapes(t *testing.T) {
	tests := map[string]struct {
		name     Name
		opts     RunOptions
		wantArgs []string
		wantDir  string
	}{
		"opencode default": {
			name:     NameOpenCode,
			wantArgs: []string{"opencode", "run", "-m", DefaultModel},
		},
		"opencode model workdir full": {
			name: NameOpenCode,
			opts: RunOptions{
				Model:        "opencode/custom",
				WorkDir:      "/tmp/work",
				Quiet:        true,
				AccessPolicy: AccessPolicy{Profile: PermissionProfileFull},
			},
			wantArgs: []string{"opencode", "run", "--dir", "/tmp/work", "-m", "opencode/custom"},
			wantDir:  "/tmp/work",
		},
		"codex default": {
			name:     NameCodex,
			wantArgs: []string{"codex", "exec", "-m", DefaultModel, "--sandbox", "workspace-write", "--json"},
		},
		"codex full output": {
			name: NameCodex,
			opts: RunOptions{
				CodexOutput: CodexOutputOptions{Mode: CodexOutputModeFull},
			},
			wantArgs: []string{"codex", "exec", "-m", DefaultModel, "--sandbox", "workspace-write"},
		},
		"codex model workdir full": {
			name: NameCodex,
			opts: RunOptions{
				Model:        "gpt-5.1-codex",
				WorkDir:      "/tmp/work",
				Quiet:        true,
				AccessPolicy: AccessPolicy{Profile: PermissionProfileFull},
			},
			wantArgs: []string{"codex", "exec", "-C", "/tmp/work", "-m", "gpt-5.1-codex", "--sandbox", "workspace-write", "-c", "approval_policy=\"never\"", "-c", "sandbox_workspace_write.network_access=true", "--skip-git-repo-check", "--ephemeral"},
			wantDir:  "/tmp/work",
		},
		"claude default": {
			name:     NameClaude,
			wantArgs: []string{"claude", "-p"},
		},
		"claude model workdir full": {
			name: NameClaude,
			opts: RunOptions{
				Model:        "claude-sonnet-4-5",
				WorkDir:      "/tmp/work",
				Quiet:        true,
				AccessPolicy: AccessPolicy{Profile: PermissionProfileFull},
			},
			wantArgs: []string{"claude", "-p"},
			wantDir:  "/tmp/work",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			provider, err := Get(tt.name)
			if err != nil {
				t.Fatalf("Get(%s): %v", tt.name, err)
			}
			cmd, err := provider.BuildCommand(context.Background(), "design chat", tt.opts)
			if err != nil {
				t.Fatalf("BuildCommand() error = %v", err)
			}
			if !reflect.DeepEqual(cmd.Args[:len(tt.wantArgs)], tt.wantArgs) {
				t.Fatalf("args prefix = %#v, want %#v", cmd.Args[:len(tt.wantArgs)], tt.wantArgs)
			}
			if tt.wantDir != "" && cmd.Dir != tt.wantDir {
				t.Fatalf("Dir = %q, want %q", cmd.Dir, tt.wantDir)
			}
			if tt.opts.Quiet && (cmd.Stdout != nil || cmd.Stderr != nil) {
				t.Fatalf("quiet command should not wire stdout/stderr")
			}
			joined := strings.Join(cmd.Args, " ")
			if !strings.Contains(joined, "design chat") {
				t.Fatalf("args %q missing prompt", joined)
			}
		})
	}
}

func TestProviderBuildCommandUsesWorkspaceSandboxForFullWorkspaceContext(t *testing.T) {
	workDir := filepath.Join(t.TempDir(), "designs", "chat")
	for _, name := range SupportedNames() {
		t.Run(string(name), func(t *testing.T) {
			provider, err := Get(name)
			if err != nil {
				t.Fatalf("Get(%s): %v", name, err)
			}
			cmd, err := provider.BuildCommand(context.Background(), "design chat", RunOptions{
				WorkDir:      workDir,
				Quiet:        true,
				ContextScope: ContextScopeWorkspace,
				AccessPolicy: AccessPolicy{
					Profile:    PermissionProfileFull,
					ReadScope:  AccessScopeAll,
					WriteScope: AccessScopeAll,
					Bash:       PermissionAllow,
					Web:        PermissionAllow,
					Workspace:  workDir,
				},
			})
			if err != nil {
				t.Fatalf("BuildCommand() error = %v", err)
			}

			joined := strings.Join(cmd.Args, " ")
			if strings.Contains(joined, "dangerously-bypass-approvals-and-sandbox") {
				t.Fatalf("command bypassed sandbox: %q", joined)
			}
			if name == NameCodex && !strings.Contains(joined, "--sandbox workspace-write") {
				t.Fatalf("codex command missing workspace sandbox: %q", joined)
			}
			if name == NameCodex && !strings.Contains(joined, "sandbox_workspace_write.network_access=true") {
				t.Fatalf("codex command missing sandbox network config: %q", joined)
			}
			if name == NameOpenCode && !envContainsPrefix(cmd.Env, "OPENCODE_CONFIG_CONTENT=") {
				t.Fatalf("opencode command missing scoped config: %#v", cmd.Env)
			}
			if name == NameClaude && !strings.Contains(joined, "--permission-mode bypassPermissions") {
				t.Fatalf("claude command missing permissive workspace mode: %q", joined)
			}
			if name == NameClaude && !strings.Contains(joined, "--settings") {
				t.Fatalf("claude command missing sandbox settings: %q", joined)
			}
			if name == NameClaude && !strings.Contains(joined, "--setting-sources project,local") {
				t.Fatalf("claude command should avoid user settings in workspace sandbox: %q", joined)
			}
			if name == NameClaude && !strings.Contains(joined, `"failIfUnavailable":true`) {
				t.Fatalf("claude command missing fail-closed sandbox config: %q", joined)
			}
			if name == NameClaude && !strings.Contains(joined, "--strict-mcp-config") {
				t.Fatalf("claude command should ignore global MCP config: %q", joined)
			}
			if name == NameClaude && !strings.Contains(joined, `--mcp-config {"mcpServers":{}}`) {
				t.Fatalf("claude command should use an empty MCP config: %q", joined)
			}
			if name == NameClaude && !strings.Contains(joined, "--disable-slash-commands") {
				t.Fatalf("claude command should disable slash commands and skills: %q", joined)
			}
			if name == NameClaude && !strings.Contains(joined, "--tools Bash,Read,Write,Edit,Glob,Grep") {
				t.Fatalf("claude command should restrict built-in tools: %q", joined)
			}
		})
	}
}

func TestCodexBuildCommandNormalizesRelativeWorkDir(t *testing.T) {
	provider, err := Get(NameCodex)
	if err != nil {
		t.Fatalf("Get(%s): %v", NameCodex, err)
	}
	workDir := filepath.Join("designs", "property-crm")
	wantWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		t.Fatalf("resolving absolute workdir: %v", err)
	}

	cmd, err := provider.BuildCommand(context.Background(), "design chat", RunOptions{
		Model:   "gpt-5.5",
		WorkDir: workDir,
		Quiet:   true,
	})
	if err != nil {
		t.Fatalf("BuildCommand() error = %v", err)
	}

	if cmd.Dir != wantWorkDir {
		t.Fatalf("Dir = %q, want %q", cmd.Dir, wantWorkDir)
	}
	args := strings.Join(cmd.Args, " ")
	if !strings.Contains(args, "-C "+wantWorkDir) {
		t.Fatalf("args %q missing normalized -C %s", args, wantWorkDir)
	}
}

func TestProviderBuildCommandWorkspaceContextSetsGitCeiling(t *testing.T) {
	workDir := filepath.Join(t.TempDir(), "designs", "chat")
	for _, name := range SupportedNames() {
		t.Run(string(name), func(t *testing.T) {
			provider, err := Get(name)
			if err != nil {
				t.Fatalf("Get(%s): %v", name, err)
			}
			cmd, err := provider.BuildCommand(context.Background(), "design chat", RunOptions{
				WorkDir:      workDir,
				Quiet:        true,
				ContextScope: ContextScopeWorkspace,
			})
			if err != nil {
				t.Fatalf("BuildCommand() error = %v", err)
			}
			want := "GIT_CEILING_DIRECTORIES=" + filepath.Dir(workDir)
			if !slices.Contains(cmd.Env, want) {
				t.Fatalf("env missing %q: %#v", want, cmd.Env)
			}
			if !slices.Contains(cmd.Env, "PWD="+workDir) {
				t.Fatalf("env missing PWD=%q: %#v", workDir, cmd.Env)
			}
			if !envContainsPrefix(cmd.Env, "PATH="+workDir+string(os.PathListSeparator)) {
				t.Fatalf("env missing workspace PATH prefix %q: %#v", workDir, cmd.Env)
			}
		})
	}
}

func TestProviderBuildCommandCWDContextDoesNotSetGitCeiling(t *testing.T) {
	provider, err := Get(NameOpenCode)
	if err != nil {
		t.Fatalf("Get(%s): %v", NameOpenCode, err)
	}
	cmd, err := provider.BuildCommand(context.Background(), "design chat", RunOptions{
		WorkDir:      filepath.Join(t.TempDir(), "designs", "chat"),
		Quiet:        true,
		ContextScope: ContextScopeCWD,
	})
	if err != nil {
		t.Fatalf("BuildCommand() error = %v", err)
	}
	for _, item := range cmd.Env {
		if strings.HasPrefix(item, "GIT_CEILING_DIRECTORIES=") {
			t.Fatalf("env unexpectedly set git ceiling: %#v", cmd.Env)
		}
	}
	if !slices.Contains(cmd.Env, "PWD="+cmd.Dir) {
		t.Fatalf("env missing PWD=%q: %#v", cmd.Dir, cmd.Env)
	}
}
