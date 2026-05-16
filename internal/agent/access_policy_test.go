package agent

import (
	"encoding/json"
	"testing"
)

func TestResolveAccessPolicyProfiles(t *testing.T) {
	tests := map[string]struct {
		opts AccessPolicyOptions
		want AccessPolicy
	}{
		"restricted defaults": {
			opts: AccessPolicyOptions{Profile: PermissionProfileRestricted},
			want: AccessPolicy{
				Profile:    PermissionProfileRestricted,
				ReadScope:  AccessScopeWorkspace,
				WriteScope: AccessScopeArtifact,
				Bash:       PermissionDeny,
				Web:        PermissionDeny,
			},
		},
		"workspace defaults": {
			opts: AccessPolicyOptions{Profile: PermissionProfileWorkspace},
			want: AccessPolicy{
				Profile:    PermissionProfileWorkspace,
				ReadScope:  AccessScopeWorkspace,
				WriteScope: AccessScopeWorkspace,
				Bash:       PermissionAsk,
				Web:        PermissionDeny,
			},
		},
		"full defaults": {
			opts: AccessPolicyOptions{Profile: PermissionProfileFull},
			want: AccessPolicy{
				Profile:    PermissionProfileFull,
				ReadScope:  AccessScopeAll,
				WriteScope: AccessScopeAll,
				Bash:       PermissionAllow,
				Web:        PermissionAllow,
			},
		},
		"overrides beat profile defaults": {
			opts: AccessPolicyOptions{
				Profile:    PermissionProfileFull,
				ReadScope:  AccessScopeRepo,
				WriteScope: AccessScopeWorkspace,
				Bash:       PermissionAsk,
				Web:        PermissionDeny,
			},
			want: AccessPolicy{
				Profile:    PermissionProfileFull,
				ReadScope:  AccessScopeRepo,
				WriteScope: AccessScopeWorkspace,
				Bash:       PermissionAsk,
				Web:        PermissionDeny,
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := ResolveAccessPolicy(tt.opts)
			if err != nil {
				t.Fatalf("ResolveAccessPolicy() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("ResolveAccessPolicy() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAccessPolicyOpenCodeConfigContent(t *testing.T) {
	policy, err := ResolveAccessPolicy(AccessPolicyOptions{
		Profile:    PermissionProfileRestricted,
		Workspace:  "/repo/designs/chat",
		Repo:       "/repo",
		Artifact:   "01-requirements.yaml",
		ReadScope:  AccessScopeWorkspace,
		WriteScope: AccessScopeArtifact,
	})
	if err != nil {
		t.Fatalf("ResolveAccessPolicy() error = %v", err)
	}

	content, err := policy.OpenCodeConfigContent()
	if err != nil {
		t.Fatalf("OpenCodeConfigContent() error = %v", err)
	}

	var cfg struct {
		Schema     string                 `json:"$schema"`
		Permission map[string]interface{} `json:"permission"`
	}
	if err := json.Unmarshal([]byte(content), &cfg); err != nil {
		t.Fatalf("config should be JSON: %v\n%s", err, content)
	}
	if cfg.Schema != "https://opencode.ai/config.json" {
		t.Fatalf("schema = %q", cfg.Schema)
	}
	if cfg.Permission["bash"] != "deny" || cfg.Permission["webfetch"] != "deny" || cfg.Permission["websearch"] != "deny" {
		t.Fatalf("unexpected denied permissions: %#v", cfg.Permission)
	}
	if cfg.Permission["external_directory"] != "deny" {
		t.Fatalf("external_directory = %#v, want deny", cfg.Permission["external_directory"])
	}
	read, ok := cfg.Permission["read"].(map[string]interface{})
	if !ok {
		t.Fatalf("read permission = %#v, want object", cfg.Permission["read"])
	}
	if read["*"] != "deny" || read["/repo/designs/chat/**"] != "allow" {
		t.Fatalf("read permission = %#v", read)
	}
	if read["**"] != "allow" {
		t.Fatalf("read permission missing relative workspace allow: %#v", read)
	}
	glob, ok := cfg.Permission["glob"].(map[string]interface{})
	if !ok {
		t.Fatalf("glob permission = %#v, want object", cfg.Permission["glob"])
	}
	if glob["*"] != "deny" || glob["/repo/designs/chat/**"] != "allow" {
		t.Fatalf("glob permission = %#v", glob)
	}
	edit, ok := cfg.Permission["edit"].(map[string]interface{})
	if !ok {
		t.Fatalf("edit permission = %#v, want object", cfg.Permission["edit"])
	}
	if edit["*"] != "deny" || edit["01-requirements.yaml"] != "allow" {
		t.Fatalf("edit permission = %#v", edit)
	}
}

func TestAccessPolicyScopesAbsoluteWorkspaceWhenWorkspaceIsOutsideRepo(t *testing.T) {
	policy, err := ResolveAccessPolicy(AccessPolicyOptions{
		Profile:   PermissionProfileRestricted,
		Workspace: "/tmp/arc-agent-designs/chat",
		Repo:      "/repo",
	})
	if err != nil {
		t.Fatalf("ResolveAccessPolicy() error = %v", err)
	}

	content, err := policy.OpenCodeConfigContent()
	if err != nil {
		t.Fatalf("OpenCodeConfigContent() error = %v", err)
	}

	var cfg struct {
		Permission map[string]interface{} `json:"permission"`
	}
	if err := json.Unmarshal([]byte(content), &cfg); err != nil {
		t.Fatalf("config should be JSON: %v\n%s", err, content)
	}
	read, ok := cfg.Permission["read"].(map[string]interface{})
	if !ok {
		t.Fatalf("read permission = %#v, want object", cfg.Permission["read"])
	}
	if read["*"] != "deny" || read["/tmp/arc-agent-designs/chat/**"] != "allow" {
		t.Fatalf("read permission = %#v", read)
	}
}

func TestAccessPolicyFullConfigAllowsBroadAccess(t *testing.T) {
	policy, err := ResolveAccessPolicy(AccessPolicyOptions{Profile: PermissionProfileFull})
	if err != nil {
		t.Fatalf("ResolveAccessPolicy() error = %v", err)
	}
	content, err := policy.OpenCodeConfigContent()
	if err != nil {
		t.Fatalf("OpenCodeConfigContent() error = %v", err)
	}

	var cfg struct {
		Permission map[string]interface{} `json:"permission"`
	}
	if err := json.Unmarshal([]byte(content), &cfg); err != nil {
		t.Fatalf("config should be JSON: %v", err)
	}
	for _, key := range []string{"read", "edit", "glob", "grep", "list", "bash", "external_directory", "webfetch", "websearch"} {
		if cfg.Permission[key] != "allow" {
			t.Fatalf("%s = %#v, want allow in %#v", key, cfg.Permission[key], cfg.Permission)
		}
	}
}
