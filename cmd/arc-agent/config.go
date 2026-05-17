package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var configForce bool

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage user-level configuration",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a default config file",
	RunE:  runConfigInit,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE:  runConfigShow,
}

var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print config file path",
	RunE:  runConfigPath,
}

var configEditCmd = &cobra.Command{
	Use:   "edit",
	Short: "Open config in $EDITOR",
	RunE:  runConfigEdit,
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a user-level configuration value",
	Args:  cobra.ExactArgs(2),
	RunE:  runConfigSet,
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a user-level configuration value",
	Args:  cobra.ExactArgs(1),
	RunE:  runConfigGet,
}

var configToggleCmd = &cobra.Command{
	Use:   "toggle <key>",
	Short: "Toggle a boolean user-level configuration value",
	Args:  cobra.ExactArgs(1),
	RunE:  runConfigToggle,
}

var configKeysCmd = &cobra.Command{
	Use:   "keys",
	Short: "List configurable keys",
	RunE:  runConfigKeys,
}

func init() {
	configInitCmd.Flags().BoolVar(&configForce, "force", false, "overwrite existing config")
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configPathCmd)
	configCmd.AddCommand(configEditCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configToggleCmd)
	configCmd.AddCommand(configKeysCmd)
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	path := selectedConfigPath()
	if _, err := os.Stat(path); err == nil && !configForce {
		return fmt.Errorf("%s already exists (use --force to overwrite)", path)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	content := `# arc-agent configuration
# All fields are optional. CLI flags always override these values.

# Default agent runtime. Supported: opencode, codex, claude.
runner: auto
agent: opencode

# Deprecated alias accepted when agent is omitted.
agent_preset: opencode

# Provider executable or compatible wrapper to run.
agent_command: opencode

# Default model for non-interactive agent sessions.
model: opencode/minimax-m2.5-free

# Optional model for validation repair attempts. Defaults to model when omitted.
repair_model:

# Prompt-level step budget injected into each agent session.
max_steps: 50

# Retry attempts after validation or retryable provider failures.
max_retries: 4

# Default working directory for arc-agent agent run. Empty means inherit the current directory.
# workdir: /path/to/workspace

# Maximum runtime for arc-agent agent run and arc-agent new.
timeout: 30m

# Include the optional deep-dives workflow stage before diagram generation.
deep_dives: false

# Base directory for generated workspaces. The prompt slug is appended.
output_dir: designs

# Render diagram.excalidraw and diagram.excalidraw.png after arc-agent new completes.
new_render_excalidraw: false

# Direct OpenCode Go thinking control. Supported: disabled, enabled, omit.
direct_thinking: disabled

# Optional Kimi thinking budget when direct_thinking is enabled. Zero uses the 1024-token default.
direct_thinking_budget_tokens: 1024

# Stream provider stdout/stderr while workflow stages run. Set false for quiet runs.
agent_output: true

# Codex output handling for automated codex exec runs.
# compact uses codex exec --json and summarizes JSONL events; full streams native output.
codex_output:
  mode: compact
  max_lines_per_message: 40
  color: true

# Agent permissions and context.
agent_permissions: full
agent_read_scope: all
agent_write_scope: all
agent_context_scope: workspace
agent_bash: allow
agent_web: allow

# Default render outputs when arc-agent render is called without --format.
# Available formats: markdown, mermaid, svg, png, excalidraw, excalidraw-svg, excalidraw-png.
render_formats:
  - markdown
  - mermaid

# Theme for diagram.excalidraw. Available values: dark, light.
excalidraw_theme: dark

# Optional image exporter for excalidraw-svg and excalidraw-png.
# Available values: excalirender, none.
excalidraw_exporter: excalirender

# Command used when excalidraw_exporter is excalirender. Empty means "excalirender" from PATH.
# excalidraw_export_command: /usr/local/bin/excalirender

# Scale passed to excalirender. 2 is a good default for readable PNG/SVG output.
excalidraw_export_scale: 2

`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "Created %s\n", path)
	return err
}

func runConfigPath(cmd *cobra.Command, args []string) error {
	_, err := fmt.Fprintln(cmd.OutOrStdout(), selectedConfigPath())
	return err
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(selectedConfigPath())
	if err != nil {
		return err
	}

	out, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}
	_, err = fmt.Fprint(cmd.OutOrStdout(), string(out))
	return err
}

func runConfigEdit(cmd *cobra.Command, args []string) error {
	path := selectedConfigPath()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "warning: %s not found — run `arc-agent config init` first\n", path)
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}

	c := exec.Command(editor, path)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

type configValueType string

const (
	configTypeString   configValueType = "string"
	configTypeBool     configValueType = "bool"
	configTypeInt      configValueType = "int"
	configTypeDuration configValueType = "duration"
	configTypeSecret   configValueType = "secret"
)

type configKeySpec struct {
	Key         string
	Type        configValueType
	Description string
	Validate    func(string) error
}

var configKeySpecs = []configKeySpec{
	{Key: "runner", Type: configTypeString, Description: "Default workflow runner", Validate: oneOf("auto", "agent", "direct")},
	{Key: "agent", Type: configTypeString, Description: "Default agent runtime", Validate: oneOf("opencode", "codex", "claude")},
	{Key: "agent_command", Type: configTypeString, Description: "Provider executable or wrapper"},
	{Key: "model", Type: configTypeString, Description: "Default model"},
	{Key: "repair_model", Type: configTypeString, Description: "Repair model"},
	{Key: "max_steps", Type: configTypeInt, Description: "Prompt-level step budget"},
	{Key: "max_retries", Type: configTypeInt, Description: "Retry attempts after validation or retryable provider failures"},
	{Key: "workdir", Type: configTypeString, Description: "Default agent working directory"},
	{Key: "timeout", Type: configTypeDuration, Description: "Maximum runtime, such as 30m"},
	{Key: "deep_dives", Type: configTypeBool, Description: "Enable optional deep-dives stage"},
	{Key: "output_dir", Type: configTypeString, Description: "Base directory for generated workspaces"},
	{Key: "new_render_excalidraw", Type: configTypeBool, Description: "Render Excalidraw output after new"},
	{Key: "direct_thinking", Type: configTypeString, Description: "Direct OpenCode Go thinking control", Validate: oneOf(config.DirectThinkingDisabled, config.DirectThinkingEnabled, config.DirectThinkingOmit)},
	{Key: "direct_thinking_budget_tokens", Type: configTypeInt, Description: "Direct OpenCode Go thinking budget tokens"},
	{Key: "agent_output", Type: configTypeBool, Description: "Stream provider output"},
	{Key: "agent_permissions", Type: configTypeString, Description: "Agent permission profile"},
	{Key: "agent_read_scope", Type: configTypeString, Description: "Agent read scope"},
	{Key: "agent_write_scope", Type: configTypeString, Description: "Agent write scope"},
	{Key: "agent_context_scope", Type: configTypeString, Description: "Agent context scope"},
	{Key: "agent_bash", Type: configTypeString, Description: "Agent shell permission"},
	{Key: "agent_web", Type: configTypeString, Description: "Agent web permission"},
	{Key: "codex_output.mode", Type: configTypeString, Description: "Codex output mode", Validate: oneOf(config.CodexOutputModeCompact, config.CodexOutputModeFull)},
	{Key: "codex_output.max_lines_per_message", Type: configTypeInt, Description: "Codex compact output line limit"},
	{Key: "codex_output.color", Type: configTypeBool, Description: "Colorize compact Codex output"},
	{Key: "cclean.verbose", Type: configTypeBool, Description: "Verbose cclean output"},
	{Key: "cclean.line_numbers", Type: configTypeBool, Description: "Show cclean line numbers"},
	{Key: "cclean.style", Type: configTypeString, Description: "cclean output style", Validate: oneOf(config.CcleanStyleDefault, config.CcleanStyleCompact, config.CcleanStyleMinimal, config.CcleanStylePlain, config.CcleanStyleRaw)},
	{Key: "excalidraw_theme", Type: configTypeString, Description: "Excalidraw theme", Validate: oneOf("dark", "light")},
	{Key: "excalidraw_exporter", Type: configTypeString, Description: "Excalidraw exporter", Validate: oneOf("excalirender", "none")},
	{Key: "excalidraw_export_command", Type: configTypeString, Description: "Excalidraw exporter command"},
	{Key: "excalidraw_export_scale", Type: configTypeInt, Description: "Excalidraw export scale"},
	{Key: "opencode_go_api_key", Type: configTypeSecret, Description: "OpenCode Go API key, stored in secrets.yaml"},
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	key, value := strings.TrimSpace(args[0]), strings.TrimSpace(args[1])
	spec, ok := findConfigKeySpec(key)
	if !ok {
		return unknownConfigKeyError(key)
	}
	if spec.Type == configTypeSecret {
		return setSecretConfigValue(cmd, key, value)
	}

	parsed, err := parseConfigValue(spec, value)
	if err != nil {
		return err
	}
	path := selectedConfigPath()
	root, err := loadConfigYAMLNode(path)
	if err != nil {
		return err
	}
	if err := setYAMLPath(root, strings.Split(key, "."), parsed); err != nil {
		return err
	}
	data, err := yaml.Marshal(root)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing config %s: %w", path, err)
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Set %s = %s in %s\n", key, value, path)
	return err
}

func runConfigGet(cmd *cobra.Command, args []string) error {
	key := strings.TrimSpace(args[0])
	spec, ok := findConfigKeySpec(key)
	if !ok {
		return unknownConfigKeyError(key)
	}
	if spec.Type == configTypeSecret {
		secrets, err := config.LoadSecrets(config.DefaultSecretsPath())
		if err != nil {
			return err
		}
		if secrets.OpenCodeGoAPIKey == "" {
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s: not set\n", key)
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s: set\n", key)
		return err
	}

	root, err := loadConfigYAMLNode(selectedConfigPath())
	if err != nil {
		return err
	}
	node := getYAMLPath(root, strings.Split(key, "."))
	if node == nil || node.Value == "" {
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s: not set\n", key)
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", key, node.Value)
	return err
}

func runConfigToggle(cmd *cobra.Command, args []string) error {
	key := strings.TrimSpace(args[0])
	spec, ok := findConfigKeySpec(key)
	if !ok {
		return unknownConfigKeyError(key)
	}
	if spec.Type != configTypeBool {
		return fmt.Errorf("config key %q is not a boolean", key)
	}

	root, err := loadConfigYAMLNode(selectedConfigPath())
	if err != nil {
		return err
	}
	current := false
	if node := getYAMLPath(root, strings.Split(key, ".")); node != nil && node.Value != "" {
		parsed, err := strconv.ParseBool(node.Value)
		if err != nil {
			return fmt.Errorf("parsing current value for %s: expected bool", key)
		}
		current = parsed
	}
	value := strconv.FormatBool(!current)
	return runConfigSet(cmd, []string{key, value})
}

func runConfigKeys(cmd *cobra.Command, args []string) error {
	specs := append([]configKeySpec(nil), configKeySpecs...)
	sort.Slice(specs, func(i, j int) bool {
		return specs[i].Key < specs[j].Key
	})
	for _, spec := range specs {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%-36s %-8s %s\n", spec.Key, spec.Type, spec.Description); err != nil {
			return err
		}
	}
	return nil
}

func setSecretConfigValue(cmd *cobra.Command, key, value string) error {
	if value == "" {
		return fmt.Errorf("%s cannot be empty", key)
	}
	path := config.DefaultSecretsPath()
	secrets, err := config.LoadSecrets(path)
	if err != nil {
		return err
	}
	secrets.OpenCodeGoAPIKey = value
	if err := config.SaveSecrets(secrets, path); err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Set %s in %s\n", key, path)
	return err
}

func findConfigKeySpec(key string) (configKeySpec, bool) {
	for _, spec := range configKeySpecs {
		if spec.Key == key {
			return spec, true
		}
	}
	return configKeySpec{}, false
}

func unknownConfigKeyError(key string) error {
	return fmt.Errorf("unknown config key %q; run `arc-agent config keys`", key)
}

func parseConfigValue(spec configKeySpec, value string) (*yaml.Node, error) {
	if spec.Validate != nil {
		if err := spec.Validate(value); err != nil {
			return nil, fmt.Errorf("invalid value for %s: %w", spec.Key, err)
		}
	}
	node := &yaml.Node{Kind: yaml.ScalarNode}
	switch spec.Type {
	case configTypeString:
		node.Tag = "!!str"
		node.Value = value
	case configTypeBool:
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return nil, fmt.Errorf("invalid value for %s: expected bool", spec.Key)
		}
		node.Tag = "!!bool"
		node.Value = strconv.FormatBool(parsed)
	case configTypeInt:
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return nil, fmt.Errorf("invalid value for %s: expected int", spec.Key)
		}
		node.Tag = "!!int"
		node.Value = strconv.Itoa(parsed)
	case configTypeDuration:
		if _, err := time.ParseDuration(value); err != nil {
			return nil, fmt.Errorf("invalid value for %s: expected duration: %w", spec.Key, err)
		}
		node.Tag = "!!str"
		node.Value = value
	default:
		return nil, fmt.Errorf("unsupported config value type %q", spec.Type)
	}
	return node, nil
}

func oneOf(allowed ...string) func(string) error {
	return func(value string) error {
		for _, candidate := range allowed {
			if value == candidate {
				return nil
			}
		}
		return fmt.Errorf("expected one of: %s", strings.Join(allowed, ", "))
	}
}

func loadConfigYAMLNode(path string) (*yaml.Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("reading config: %w", err)
		}
		return emptyYAMLDocument(), nil
	}
	if strings.TrimSpace(string(data)) == "" {
		return emptyYAMLDocument(), nil
	}
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	if root.Kind == 0 {
		return emptyYAMLDocument(), nil
	}
	return &root, nil
}

func emptyYAMLDocument() *yaml.Node {
	return &yaml.Node{
		Kind:    yaml.DocumentNode,
		Content: []*yaml.Node{{Kind: yaml.MappingNode}},
	}
}

func setYAMLPath(root *yaml.Node, parts []string, value *yaml.Node) error {
	if len(parts) == 0 {
		return fmt.Errorf("config key cannot be empty")
	}
	mapping, err := rootMapping(root)
	if err != nil {
		return err
	}
	for len(parts) > 1 {
		key := parts[0]
		child := mappingValue(mapping, key)
		if child == nil {
			child = &yaml.Node{Kind: yaml.MappingNode}
			mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, child)
		}
		if child.Kind != yaml.MappingNode {
			child.Kind = yaml.MappingNode
			child.Tag = ""
			child.Value = ""
			child.Content = nil
		}
		mapping = child
		parts = parts[1:]
	}
	key := parts[0]
	if existing := mappingValue(mapping, key); existing != nil {
		*existing = *value
		return nil
	}
	mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, value)
	return nil
}

func getYAMLPath(root *yaml.Node, parts []string) *yaml.Node {
	if len(parts) == 0 {
		return nil
	}
	mapping, err := rootMapping(root)
	if err != nil {
		return nil
	}
	for i, key := range parts {
		node := mappingValue(mapping, key)
		if node == nil {
			return nil
		}
		if i == len(parts)-1 {
			return node
		}
		if node.Kind != yaml.MappingNode {
			return nil
		}
		mapping = node
	}
	return nil
}

func rootMapping(root *yaml.Node) (*yaml.Node, error) {
	if root.Kind == yaml.DocumentNode {
		if len(root.Content) == 0 {
			root.Content = append(root.Content, &yaml.Node{Kind: yaml.MappingNode})
		}
		if root.Content[0].Kind != yaml.MappingNode {
			return nil, fmt.Errorf("config root must be a mapping")
		}
		return root.Content[0], nil
	}
	if root.Kind == yaml.MappingNode {
		return root, nil
	}
	return nil, fmt.Errorf("config root must be a mapping")
}

func mappingValue(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

func resetConfigOptions() {
	configForce = false
	configPathOverride = ""
}
