package agent

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	DefaultCommand  = "opencode"
	DefaultPreset   = string(DefaultName)
	DefaultModel    = "opencode/minimax-m2.5-free"
	DefaultMaxSteps = 50
)

type Name string
type ContextScope string

const (
	DefaultName  Name = NameOpenCode
	NameOpenCode Name = "opencode"
	NameCodex    Name = "codex"
	NameClaude   Name = "claude"
)

const (
	ContextScopeWorkspace ContextScope = "workspace"
	ContextScopeCWD       ContextScope = "cwd"
)

type RuntimeConfig struct {
	Command string
	Model   string
}

type Provider interface {
	Name() Name
	DefaultCommand() string
	BuildCommand(ctx context.Context, prompt string, opts RunOptions) (*exec.Cmd, error)
	Validate(ctx context.Context, cfg RuntimeConfig) error
	Version(ctx context.Context, cfg RuntimeConfig) (string, error)
}

type RunOptions struct {
	Command      string
	Model        string
	WorkDir      string
	Quiet        bool
	MaxSteps     int
	LogPath      string
	ContextScope ContextScope
	AccessPolicy AccessPolicy
	CodexOutput  CodexOutputOptions
	CleanOutput  CleanOutputOptions
	Stdout       io.Writer
	Stderr       io.Writer
}

func SupportedNames() []Name {
	return []Name{NameOpenCode, NameCodex, NameClaude}
}

func Get(name Name) (Provider, error) {
	switch EffectiveName(string(name)) {
	case NameOpenCode:
		return NewOpenCode(), nil
	case NameCodex:
		return Codex{}, nil
	case NameClaude:
		return Claude{}, nil
	default:
		return nil, fmt.Errorf("unsupported agent %q (supported: %s)", name, SupportedNamesString())
	}
}

func SupportedNamesString() string {
	names := SupportedNames()
	values := make([]string, 0, len(names))
	for _, name := range names {
		values = append(values, string(name))
	}
	return strings.Join(values, ", ")
}

func EffectiveName(name string) Name {
	value := Name(strings.TrimSpace(name))
	if value == "" {
		return DefaultName
	}
	return value
}

func EffectiveModel(model string) string {
	if strings.TrimSpace(model) == "" {
		return DefaultModel
	}
	return strings.TrimSpace(model)
}

func EffectiveCommand(command string) string {
	if strings.TrimSpace(command) == "" {
		return DefaultCommand
	}
	return strings.TrimSpace(command)
}

func EffectiveProviderCommand(provider Provider, command string) string {
	if strings.TrimSpace(command) != "" {
		return strings.TrimSpace(command)
	}
	return provider.DefaultCommand()
}

func EffectiveMaxSteps(maxSteps int) int {
	if maxSteps <= 0 {
		return DefaultMaxSteps
	}
	return maxSteps
}

func EffectiveContextScope(scope ContextScope) ContextScope {
	switch scope {
	case "", ContextScopeWorkspace:
		return ContextScopeWorkspace
	case ContextScopeCWD:
		return ContextScopeCWD
	default:
		return scope
	}
}

func ValidContextScope(scope ContextScope) bool {
	return scope == ContextScopeWorkspace || scope == ContextScopeCWD
}

func ShellArgs(args []string) string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = shellQuote(arg)
	}
	return strings.Join(quoted, " ")
}

func CommandLine(ctx context.Context, providerName Name, prompt string, opts RunOptions) (string, error) {
	provider, err := Get(providerName)
	if err != nil {
		return "", err
	}
	cmd, err := provider.BuildCommand(ctx, prompt, opts)
	if err != nil {
		return "", err
	}
	return ShellArgs(cmd.Args), nil
}

func commandPath(command string) error {
	if _, err := exec.LookPath(command); err != nil {
		return fmt.Errorf("%s not found in PATH", command)
	}
	return nil
}

func effectivePolicy(policy AccessPolicy) AccessPolicy {
	if policy.Profile == "" {
		policy.Profile = PermissionProfileRestricted
	}
	defaults, err := policyForProfile(policy.Profile)
	if err == nil {
		if policy.ReadScope == "" {
			policy.ReadScope = defaults.ReadScope
		}
		if policy.WriteScope == "" {
			policy.WriteScope = defaults.WriteScope
		}
		if policy.Bash == "" {
			policy.Bash = defaults.Bash
		}
		if policy.Web == "" {
			policy.Web = defaults.Web
		}
	}
	return policy
}

func workspaceSandboxPolicy(policy AccessPolicy, workDir string, scope ContextScope) AccessPolicy {
	policy = effectivePolicy(policy)
	if EffectiveContextScope(scope) != ContextScopeWorkspace || workDir == "" {
		return policy
	}
	policy.Workspace = firstNonEmpty(policy.Workspace, workDir)
	if policy.ReadScope == "" || policy.ReadScope == AccessScopeAll || policy.ReadScope == AccessScopeRepo {
		policy.ReadScope = AccessScopeWorkspace
	}
	if policy.WriteScope == "" || policy.WriteScope == AccessScopeAll || policy.WriteScope == AccessScopeRepo {
		policy.WriteScope = AccessScopeWorkspace
	}
	return policy
}

func agentUsesCallerContext(workDir string, scope ContextScope) bool {
	return EffectiveContextScope(scope) != ContextScopeWorkspace || strings.TrimSpace(workDir) == ""
}

func applyContextScopeEnv(cmd *exec.Cmd, workDir string, scope ContextScope) {
	if workDir != "" {
		cmd.Env = setEnvValue(cmd.Env, "PWD", workDir)
	}
	if EffectiveContextScope(scope) != ContextScopeWorkspace || workDir == "" {
		return
	}
	cmd.Env = prependEnvPath(cmd.Env, workDir)
	cmd.Env = setEnvValue(cmd.Env, "GIT_CEILING_DIRECTORIES", filepath.Dir(workDir))
}

func setEnvValue(env []string, key string, value string) []string {
	if env == nil {
		env = os.Environ()
	}
	prefix := key + "="
	for i, item := range env {
		if strings.HasPrefix(item, prefix) {
			env[i] = prefix + value
			return env
		}
	}
	return append(env, prefix+value)
}

func prependEnvPath(env []string, dir string) []string {
	if env == nil {
		env = os.Environ()
	}
	prefix := "PATH="
	for i, item := range env {
		if strings.HasPrefix(item, prefix) {
			env[i] = prefix + dir + string(os.PathListSeparator) + strings.TrimPrefix(item, prefix)
			return env
		}
	}
	return append(env, prefix+dir)
}

func normalizedWorkDir(workDir string) (string, error) {
	value := strings.TrimSpace(workDir)
	if value == "" {
		return "", nil
	}
	absolute, err := filepath.Abs(value)
	if err != nil {
		return "", fmt.Errorf("resolving workdir %s: %w", value, err)
	}
	return absolute, nil
}

func withStepBudget(prompt string, maxSteps int) string {
	steps := EffectiveMaxSteps(maxSteps)
	return fmt.Sprintf(`%s

Execution budget:
- Work non-interactively.
- Use at most %d agent steps.
- Return the final answer directly.`, prompt, steps)
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if strings.IndexFunc(s, func(r rune) bool {
		return r != '-' && r != '_' && r != '/' && r != '.' && r != ':' &&
			(r < '0' || r > '9') &&
			(r < 'A' || r > 'Z') &&
			(r < 'a' || r > 'z')
	}) == -1 {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}
