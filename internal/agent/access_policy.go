package agent

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

type PermissionProfile string
type AccessScope string
type PermissionAction string

const (
	PermissionProfileRestricted PermissionProfile = "restricted"
	PermissionProfileWorkspace  PermissionProfile = "workspace"
	PermissionProfileFull       PermissionProfile = "full"

	AccessScopeArtifact  AccessScope = "artifact"
	AccessScopeWorkspace AccessScope = "workspace"
	AccessScopeRepo      AccessScope = "repo"
	AccessScopeAll       AccessScope = "all"

	PermissionDeny  PermissionAction = "deny"
	PermissionAsk   PermissionAction = "ask"
	PermissionAllow PermissionAction = "allow"
)

type AccessPolicyOptions struct {
	Profile    PermissionProfile
	ReadScope  AccessScope
	WriteScope AccessScope
	Bash       PermissionAction
	Web        PermissionAction
	Workspace  string
	Repo       string
	Artifact   string
}

type AccessPolicy struct {
	Profile    PermissionProfile
	ReadScope  AccessScope
	WriteScope AccessScope
	Bash       PermissionAction
	Web        PermissionAction
	Workspace  string
	Repo       string
	Artifact   string
}

func ResolveAccessPolicy(opts AccessPolicyOptions) (AccessPolicy, error) {
	profile := opts.Profile
	if profile == "" {
		profile = PermissionProfileRestricted
	}
	policy, err := policyForProfile(profile)
	if err != nil {
		return AccessPolicy{}, err
	}
	if opts.ReadScope != "" {
		policy.ReadScope = opts.ReadScope
	}
	if opts.WriteScope != "" {
		policy.WriteScope = opts.WriteScope
	}
	if opts.Bash != "" {
		policy.Bash = opts.Bash
	}
	if opts.Web != "" {
		policy.Web = opts.Web
	}
	policy.Workspace = strings.TrimSpace(opts.Workspace)
	policy.Repo = strings.TrimSpace(opts.Repo)
	policy.Artifact = strings.TrimSpace(opts.Artifact)
	if err := policy.validate(); err != nil {
		return AccessPolicy{}, err
	}
	return policy, nil
}

func (p AccessPolicy) WithArtifact(artifact string) AccessPolicy {
	p.Artifact = strings.TrimSpace(artifact)
	return p
}

func (p AccessPolicy) CanRunValidation() bool {
	return p.Bash == PermissionAsk || p.Bash == PermissionAllow
}

func (p AccessPolicy) OpenCodeConfigContent() (string, error) {
	permission := map[string]interface{}{
		"read":               p.pathPermission(p.ReadScope, PermissionAllow),
		"glob":               p.pathPermission(p.ReadScope, PermissionAllow),
		"grep":               p.pathPermission(p.ReadScope, PermissionAllow),
		"list":               p.pathPermission(p.ReadScope, PermissionAllow),
		"edit":               p.pathPermission(p.WriteScope, PermissionAllow),
		"bash":               string(p.Bash),
		"webfetch":           string(p.Web),
		"websearch":          string(p.Web),
		"external_directory": p.externalDirectoryPermission(),
	}
	cfg := map[string]interface{}{
		"$schema":    "https://opencode.ai/config.json",
		"permission": permission,
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return "", fmt.Errorf("marshaling opencode config: %w", err)
	}
	return string(data), nil
}

func policyForProfile(profile PermissionProfile) (AccessPolicy, error) {
	switch profile {
	case PermissionProfileRestricted:
		return AccessPolicy{
			Profile:    PermissionProfileRestricted,
			ReadScope:  AccessScopeWorkspace,
			WriteScope: AccessScopeArtifact,
			Bash:       PermissionDeny,
			Web:        PermissionDeny,
		}, nil
	case PermissionProfileWorkspace:
		return AccessPolicy{
			Profile:    PermissionProfileWorkspace,
			ReadScope:  AccessScopeWorkspace,
			WriteScope: AccessScopeWorkspace,
			Bash:       PermissionAsk,
			Web:        PermissionDeny,
		}, nil
	case PermissionProfileFull:
		return AccessPolicy{
			Profile:    PermissionProfileFull,
			ReadScope:  AccessScopeAll,
			WriteScope: AccessScopeAll,
			Bash:       PermissionAllow,
			Web:        PermissionAllow,
		}, nil
	default:
		return AccessPolicy{}, fmt.Errorf("unknown agent permissions profile %q (valid: restricted, workspace, full)", profile)
	}
}

func (p AccessPolicy) validate() error {
	if !validReadScope(p.ReadScope) {
		return fmt.Errorf("unknown agent read scope %q (valid: workspace, repo, all)", p.ReadScope)
	}
	if !validWriteScope(p.WriteScope) {
		return fmt.Errorf("unknown agent write scope %q (valid: artifact, workspace, repo, all)", p.WriteScope)
	}
	if !validPermissionAction(p.Bash) {
		return fmt.Errorf("unknown agent bash permission %q (valid: deny, ask, allow)", p.Bash)
	}
	if !validPermissionAction(p.Web) {
		return fmt.Errorf("unknown agent web permission %q (valid: deny, ask, allow)", p.Web)
	}
	return nil
}

func validReadScope(scope AccessScope) bool {
	return scope == AccessScopeWorkspace || scope == AccessScopeRepo || scope == AccessScopeAll
}

func validWriteScope(scope AccessScope) bool {
	return scope == AccessScopeArtifact || scope == AccessScopeWorkspace || scope == AccessScopeRepo || scope == AccessScopeAll
}

func validPermissionAction(action PermissionAction) bool {
	return action == PermissionDeny || action == PermissionAsk || action == PermissionAllow
}

func (p AccessPolicy) pathPermission(scope AccessScope, action PermissionAction) interface{} {
	switch scope {
	case AccessScopeArtifact:
		rules := map[string]string{"*": string(PermissionDeny)}
		if p.Artifact != "" {
			rules[p.Artifact] = string(action)
			rules["./"+p.Artifact] = string(action)
			if p.Workspace != "" {
				rules[filepath.Join(p.Workspace, p.Artifact)] = string(action)
			}
		}
		return rules
	case AccessScopeWorkspace:
		rules := map[string]string{"*": string(action)}
		if workspaceIsInsideRepo(p.Workspace, p.Repo) {
			rules["*"] = string(PermissionDeny)
		}
		for _, pattern := range workspacePatterns(p.Workspace, p.Repo) {
			rules[pattern] = string(action)
		}
		return rules
	case AccessScopeAll:
		return string(action)
	case AccessScopeRepo:
		return string(action)
	default:
		return string(PermissionDeny)
	}
}

func workspacePatterns(workspace string, repo string) []string {
	workspace = strings.TrimSpace(workspace)
	if workspace == "" {
		return nil
	}

	patterns := []string{
		filepath.Join(workspace, "**"),
	}
	if abs := absoluteWorkspace(workspace, repo); abs != "" && abs != workspace {
		patterns = append(patterns, filepath.Join(abs, "**"))
	}
	return uniquePermissionPatterns(patterns)
}

func absoluteWorkspace(workspace string, repo string) string {
	if filepath.IsAbs(workspace) {
		return filepath.Clean(workspace)
	}
	if strings.TrimSpace(repo) != "" {
		return filepath.Join(filepath.Clean(repo), workspace)
	}
	abs, err := filepath.Abs(workspace)
	if err != nil {
		return ""
	}
	return abs
}

func workspaceIsInsideRepo(workspace string, repo string) bool {
	repo = strings.TrimSpace(repo)
	if workspace == "" || repo == "" {
		return false
	}
	absWorkspace := absoluteWorkspace(workspace, repo)
	if absWorkspace == "" {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(repo), absWorkspace)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func uniquePermissionPatterns(patterns []string) []string {
	seen := make(map[string]struct{}, len(patterns))
	out := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		pattern = filepath.Clean(pattern)
		if pattern == "." || pattern == "" {
			continue
		}
		if _, ok := seen[pattern]; ok {
			continue
		}
		seen[pattern] = struct{}{}
		out = append(out, pattern)
	}
	return out
}

func (p AccessPolicy) externalDirectoryPermission() interface{} {
	if p.ReadScope == AccessScopeAll || p.WriteScope == AccessScopeAll {
		return string(PermissionAllow)
	}
	if p.ReadScope == AccessScopeRepo || p.WriteScope == AccessScopeRepo {
		repo := strings.TrimSpace(p.Repo)
		if repo == "" {
			return string(PermissionAsk)
		}
		return map[string]string{
			"*":                       string(PermissionDeny),
			filepath.Join(repo, "**"): string(PermissionAllow),
		}
	}
	return string(PermissionDeny)
}
