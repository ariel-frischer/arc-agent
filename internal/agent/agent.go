package agent

import (
	"context"
	"fmt"
	"io"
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

const (
	DefaultName  Name = NameOpenCode
	NameOpenCode Name = "opencode"
	NameCodex    Name = "codex"
	NameClaude   Name = "claude"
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
	return policy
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
