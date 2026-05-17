// Package config manages user-level configuration for arc-agent.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	EnvConfigPath                 = "ARC_AGENT_CONFIG"
	EnvAgent                      = "ARC_AGENT_AGENT"
	EnvAgentCommand               = "ARC_AGENT_COMMAND"
	EnvWorkDir                    = "ARC_AGENT_WORKDIR"
	EnvTimeout                    = "ARC_AGENT_TIMEOUT"
	EnvAgentPermissions           = "ARC_AGENT_PERMISSIONS"
	EnvAgentReadScope             = "ARC_AGENT_READ_SCOPE"
	EnvAgentWriteScope            = "ARC_AGENT_WRITE_SCOPE"
	EnvAgentContextScope          = "ARC_AGENT_CONTEXT_SCOPE"
	EnvAgentBash                  = "ARC_AGENT_BASH"
	EnvAgentWeb                   = "ARC_AGENT_WEB"
	EnvDirectThinking             = "ARC_AGENT_DIRECT_THINKING"
	EnvDirectThinkingBudgetTokens = "ARC_AGENT_DIRECT_THINKING_BUDGET_TOKENS"
	EnvCcleanVerbose              = "ARC_AGENT_CCLEAN_VERBOSE"
	EnvCcleanLineNums             = "ARC_AGENT_CCLEAN_LINE_NUMBERS"
	EnvCcleanStyle                = "ARC_AGENT_CCLEAN_STYLE"
)

const (
	CodexOutputModeCompact = "compact"
	CodexOutputModeFull    = "full"
	CcleanStyleDefault     = "default"
	CcleanStyleCompact     = "compact"
	CcleanStyleMinimal     = "minimal"
	CcleanStylePlain       = "plain"
	CcleanStyleRaw         = "raw"
	DirectThinkingDisabled = "disabled"
	DirectThinkingEnabled  = "enabled"
	DirectThinkingOmit     = "omit"

	MinDirectThinkingBudgetTokens     = 1024
	DefaultDirectThinkingBudgetTokens = 4096
)

type CodexOutputConfig struct {
	Mode               string `yaml:"mode,omitempty"`
	MaxLinesPerMessage int    `yaml:"max_lines_per_message,omitempty"`
	Color              *bool  `yaml:"color,omitempty"`
}

type CcleanConfig struct {
	Verbose     bool   `yaml:"verbose,omitempty"`
	LineNumbers bool   `yaml:"line_numbers,omitempty"`
	Style       string `yaml:"style,omitempty"`
}

func (c CcleanConfig) IsZero() bool {
	return !c.Verbose && !c.LineNumbers && strings.TrimSpace(c.Style) == ""
}

// DefaultDir returns ~/.config/arc-agent.
func DefaultDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(dir, "arc-agent")
}

// DefaultPath returns ~/.config/arc-agent/config.yaml.
func DefaultPath() string {
	return filepath.Join(DefaultDir(), "config.yaml")
}

// DefaultSecretsPath returns ~/.config/arc-agent/secrets.yaml.
func DefaultSecretsPath() string {
	return filepath.Join(DefaultDir(), "secrets.yaml")
}

// Path returns the effective config path using CLI override, env override, then default.
func Path(override string) string {
	if path := strings.TrimSpace(override); path != "" {
		return path
	}
	if path := strings.TrimSpace(os.Getenv(EnvConfigPath)); path != "" {
		return path
	}
	return DefaultPath()
}

// Config holds user-level defaults for arc-agent.
// All fields are optional — zero values mean "use CLI default".
type Config struct {
	Runner                     string            `yaml:"runner,omitempty"`
	Agent                      string            `yaml:"agent,omitempty"`
	AgentPreset                string            `yaml:"agent_preset,omitempty"`
	AgentCommand               string            `yaml:"agent_command,omitempty"`
	Model                      string            `yaml:"model,omitempty"`
	RepairModel                string            `yaml:"repair_model,omitempty"`
	MaxSteps                   int               `yaml:"max_steps,omitempty"`
	MaxRetries                 int               `yaml:"max_retries,omitempty"`
	WorkDir                    string            `yaml:"workdir,omitempty"`
	Timeout                    time.Duration     `yaml:"-"`
	DeepDives                  bool              `yaml:"deep_dives,omitempty"`
	OutputDir                  string            `yaml:"output_dir,omitempty"`
	NewRenderExcalidraw        bool              `yaml:"new_render_excalidraw,omitempty"`
	AgentOutput                *bool             `yaml:"agent_output,omitempty"`
	AgentPermissions           string            `yaml:"agent_permissions,omitempty"`
	AgentReadScope             string            `yaml:"agent_read_scope,omitempty"`
	AgentWriteScope            string            `yaml:"agent_write_scope,omitempty"`
	AgentContextScope          string            `yaml:"agent_context_scope,omitempty"`
	AgentBash                  string            `yaml:"agent_bash,omitempty"`
	AgentWeb                   string            `yaml:"agent_web,omitempty"`
	DirectThinking             string            `yaml:"direct_thinking,omitempty"`
	DirectThinkingBudgetTokens int               `yaml:"direct_thinking_budget_tokens,omitempty"`
	Cclean                     CcleanConfig      `yaml:"cclean,omitempty"`
	CodexOutput                CodexOutputConfig `yaml:"codex_output,omitempty"`
	RenderFormats              []string          `yaml:"render_formats,omitempty"`
	ExcalidrawTheme            string            `yaml:"excalidraw_theme,omitempty"`
	ExcalidrawExporter         string            `yaml:"excalidraw_exporter,omitempty"`
	ExcalidrawExportCommand    string            `yaml:"excalidraw_export_command,omitempty"`
	ExcalidrawExportScale      int               `yaml:"excalidraw_export_scale,omitempty"`
}

// Secrets holds user-level sensitive values for arc-agent.
// Keep this separate from Config so normal defaults can be shared without
// leaking credentials.
type Secrets struct {
	OpenCodeGoAPIKey string `yaml:"opencode_go_api_key,omitempty"`
}

type configYAML struct {
	Runner                     string            `yaml:"runner,omitempty"`
	Agent                      string            `yaml:"agent,omitempty"`
	AgentPreset                string            `yaml:"agent_preset,omitempty"`
	AgentCommand               string            `yaml:"agent_command,omitempty"`
	Model                      string            `yaml:"model,omitempty"`
	RepairModel                string            `yaml:"repair_model,omitempty"`
	MaxSteps                   int               `yaml:"max_steps,omitempty"`
	MaxRetries                 int               `yaml:"max_retries,omitempty"`
	WorkDir                    string            `yaml:"workdir,omitempty"`
	Timeout                    string            `yaml:"timeout,omitempty"`
	DeepDives                  bool              `yaml:"deep_dives,omitempty"`
	OutputDir                  string            `yaml:"output_dir,omitempty"`
	NewRenderExcalidraw        bool              `yaml:"new_render_excalidraw,omitempty"`
	AgentOutput                *bool             `yaml:"agent_output,omitempty"`
	AgentPermissions           string            `yaml:"agent_permissions,omitempty"`
	AgentReadScope             string            `yaml:"agent_read_scope,omitempty"`
	AgentWriteScope            string            `yaml:"agent_write_scope,omitempty"`
	AgentContextScope          string            `yaml:"agent_context_scope,omitempty"`
	AgentBash                  string            `yaml:"agent_bash,omitempty"`
	AgentWeb                   string            `yaml:"agent_web,omitempty"`
	DirectThinking             string            `yaml:"direct_thinking,omitempty"`
	DirectThinkingBudgetTokens int               `yaml:"direct_thinking_budget_tokens,omitempty"`
	Cclean                     CcleanConfig      `yaml:"cclean,omitempty"`
	CodexOutput                CodexOutputConfig `yaml:"codex_output,omitempty"`
	RenderFormats              []string          `yaml:"render_formats,omitempty"`
	ExcalidrawTheme            string            `yaml:"excalidraw_theme,omitempty"`
	ExcalidrawExporter         string            `yaml:"excalidraw_exporter,omitempty"`
	ExcalidrawExportCommand    string            `yaml:"excalidraw_export_command,omitempty"`
	ExcalidrawExportScale      int               `yaml:"excalidraw_export_scale,omitempty"`
}

func (c Config) MarshalYAML() (interface{}, error) {
	out := configYAML{
		Runner:                     c.Runner,
		Agent:                      c.Agent,
		AgentPreset:                c.AgentPreset,
		AgentCommand:               c.AgentCommand,
		Model:                      c.Model,
		RepairModel:                c.RepairModel,
		MaxSteps:                   c.MaxSteps,
		MaxRetries:                 c.MaxRetries,
		WorkDir:                    c.WorkDir,
		DeepDives:                  c.DeepDives,
		OutputDir:                  c.OutputDir,
		NewRenderExcalidraw:        c.NewRenderExcalidraw,
		AgentOutput:                c.AgentOutput,
		AgentPermissions:           c.AgentPermissions,
		AgentReadScope:             c.AgentReadScope,
		AgentWriteScope:            c.AgentWriteScope,
		AgentContextScope:          c.AgentContextScope,
		AgentBash:                  c.AgentBash,
		AgentWeb:                   c.AgentWeb,
		DirectThinking:             c.DirectThinking,
		DirectThinkingBudgetTokens: c.DirectThinkingBudgetTokens,
		Cclean:                     c.Cclean,
		CodexOutput:                c.CodexOutput,
		RenderFormats:              c.RenderFormats,
		ExcalidrawTheme:            c.ExcalidrawTheme,
		ExcalidrawExporter:         c.ExcalidrawExporter,
		ExcalidrawExportCommand:    c.ExcalidrawExportCommand,
		ExcalidrawExportScale:      c.ExcalidrawExportScale,
	}
	if c.Timeout > 0 {
		out.Timeout = c.Timeout.String()
	}
	return out, nil
}

func (c *Config) UnmarshalYAML(value *yaml.Node) error {
	var raw configYAML
	if err := value.Decode(&raw); err != nil {
		return err
	}

	c.Runner = raw.Runner
	c.Agent = raw.Agent
	c.AgentPreset = raw.AgentPreset
	c.AgentCommand = raw.AgentCommand
	c.Model = raw.Model
	c.RepairModel = raw.RepairModel
	c.MaxSteps = raw.MaxSteps
	c.MaxRetries = raw.MaxRetries
	c.WorkDir = raw.WorkDir
	c.DeepDives = raw.DeepDives
	c.OutputDir = raw.OutputDir
	c.NewRenderExcalidraw = raw.NewRenderExcalidraw
	c.AgentOutput = raw.AgentOutput
	c.AgentPermissions = raw.AgentPermissions
	c.AgentReadScope = raw.AgentReadScope
	c.AgentWriteScope = raw.AgentWriteScope
	c.AgentContextScope = raw.AgentContextScope
	c.AgentBash = raw.AgentBash
	c.AgentWeb = raw.AgentWeb
	c.DirectThinking = raw.DirectThinking
	c.DirectThinkingBudgetTokens = raw.DirectThinkingBudgetTokens
	c.Cclean = raw.Cclean
	c.CodexOutput = raw.CodexOutput
	c.RenderFormats = raw.RenderFormats
	c.ExcalidrawTheme = raw.ExcalidrawTheme
	c.ExcalidrawExporter = raw.ExcalidrawExporter
	c.ExcalidrawExportCommand = raw.ExcalidrawExportCommand
	c.ExcalidrawExportScale = raw.ExcalidrawExportScale
	if timeout := strings.TrimSpace(raw.Timeout); timeout != "" {
		parsed, err := time.ParseDuration(timeout)
		if err != nil {
			return fmt.Errorf("parsing timeout: %w", err)
		}
		c.Timeout = parsed
	}
	if err := validateCodexOutput(c.CodexOutput); err != nil {
		return err
	}
	if err := validateCclean(c.Cclean); err != nil {
		return err
	}
	if err := validateDirectThinking(c.DirectThinking, c.DirectThinkingBudgetTokens); err != nil {
		return err
	}
	return nil
}

func validateCodexOutput(cfg CodexOutputConfig) error {
	mode := strings.TrimSpace(cfg.Mode)
	if mode != "" && mode != CodexOutputModeCompact && mode != CodexOutputModeFull {
		return fmt.Errorf("codex_output.mode must be one of: compact, full")
	}
	if cfg.MaxLinesPerMessage < 0 {
		return fmt.Errorf("codex_output.max_lines_per_message must be at least 1 when set")
	}
	return nil
}

func validateCclean(cfg CcleanConfig) error {
	style := strings.TrimSpace(cfg.Style)
	switch style {
	case "", CcleanStyleDefault, CcleanStyleCompact, CcleanStyleMinimal, CcleanStylePlain, CcleanStyleRaw:
		return nil
	default:
		return fmt.Errorf("cclean.style must be one of: default, compact, minimal, plain, raw")
	}
}

func validateDirectThinking(thinking string, budgetTokens int) error {
	switch strings.TrimSpace(thinking) {
	case "", DirectThinkingDisabled, DirectThinkingEnabled, DirectThinkingOmit:
	default:
		return fmt.Errorf("direct_thinking must be one of: disabled, enabled, omit")
	}
	if budgetTokens < 0 || (budgetTokens > 0 && budgetTokens < MinDirectThinkingBudgetTokens) {
		return fmt.Errorf("direct_thinking_budget_tokens must be 0 or >= %d", MinDirectThinkingBudgetTokens)
	}
	return nil
}

// Load reads config from path. Returns empty config (no error) if file is missing.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := &Config{}
			if err := applyEnv(cfg); err != nil {
				return nil, err
			}
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	if err := applyEnv(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Save writes config to path, creating parent directories as needed.
func Save(cfg *Config, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing config %s: %w", path, err)
	}
	return nil
}

// LoadSecrets reads secrets from path. Returns empty secrets if the file is missing.
func LoadSecrets(path string) (*Secrets, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Secrets{}, nil
		}
		return nil, fmt.Errorf("reading secrets: %w", err)
	}

	var secrets Secrets
	if err := yaml.Unmarshal(data, &secrets); err != nil {
		return nil, fmt.Errorf("parsing secrets %s: %w", path, err)
	}
	return &secrets, nil
}

// SaveSecrets writes secrets to path, creating parent directories as needed.
func SaveSecrets(secrets *Secrets, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("creating secrets directory: %w", err)
	}

	data, err := yaml.Marshal(secrets)
	if err != nil {
		return fmt.Errorf("marshaling secrets: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("writing secrets %s: %w", path, err)
	}
	return nil
}

// BoolPtr returns a pointer to b.
func BoolPtr(b bool) *bool {
	return &b
}

// BoolVal returns the value of a *bool, or the fallback if nil.
func BoolVal(p *bool, fallback bool) bool {
	if p != nil {
		return *p
	}
	return fallback
}

func applyEnv(cfg *Config) error {
	if agent := strings.TrimSpace(os.Getenv(EnvAgent)); agent != "" {
		cfg.Agent = agent
	}
	if command := strings.TrimSpace(os.Getenv(EnvAgentCommand)); command != "" {
		cfg.AgentCommand = command
	}
	if workDir := strings.TrimSpace(os.Getenv(EnvWorkDir)); workDir != "" {
		cfg.WorkDir = workDir
	}
	if timeout := strings.TrimSpace(os.Getenv(EnvTimeout)); timeout != "" {
		value, err := time.ParseDuration(timeout)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", EnvTimeout, err)
		}
		cfg.Timeout = value
	}
	if value := strings.TrimSpace(os.Getenv(EnvAgentPermissions)); value != "" {
		cfg.AgentPermissions = value
	}
	if value := strings.TrimSpace(os.Getenv(EnvAgentReadScope)); value != "" {
		cfg.AgentReadScope = value
	}
	if value := strings.TrimSpace(os.Getenv(EnvAgentWriteScope)); value != "" {
		cfg.AgentWriteScope = value
	}
	if value := strings.TrimSpace(os.Getenv(EnvAgentContextScope)); value != "" {
		cfg.AgentContextScope = value
	}
	if value := strings.TrimSpace(os.Getenv(EnvAgentBash)); value != "" {
		cfg.AgentBash = value
	}
	if value := strings.TrimSpace(os.Getenv(EnvAgentWeb)); value != "" {
		cfg.AgentWeb = value
	}
	if value := strings.TrimSpace(os.Getenv(EnvDirectThinking)); value != "" {
		cfg.DirectThinking = value
	}
	if value := strings.TrimSpace(os.Getenv(EnvDirectThinkingBudgetTokens)); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", EnvDirectThinkingBudgetTokens, err)
		}
		cfg.DirectThinkingBudgetTokens = parsed
	}
	if value := strings.TrimSpace(os.Getenv(EnvCcleanVerbose)); value != "" {
		cfg.Cclean.Verbose = parseEnvBool(value)
	}
	if value := strings.TrimSpace(os.Getenv(EnvCcleanLineNums)); value != "" {
		cfg.Cclean.LineNumbers = parseEnvBool(value)
	}
	if value := strings.TrimSpace(os.Getenv(EnvCcleanStyle)); value != "" {
		cfg.Cclean.Style = value
	}
	if err := validateDirectThinking(cfg.DirectThinking, cfg.DirectThinkingBudgetTokens); err != nil {
		return err
	}
	return nil
}

func parseEnvBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
