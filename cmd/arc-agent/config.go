package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/internal/config"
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

func init() {
	configInitCmd.Flags().BoolVar(&configForce, "force", false, "overwrite existing config")
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configPathCmd)
	configCmd.AddCommand(configEditCmd)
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

# Validation repair attempts per generated workflow stage.
max_retries: 2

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

# Stream provider stdout/stderr while workflow stages run. Set false for quiet runs.
agent_output: true

# Codex output handling for automated codex exec runs.
# compact uses codex exec --json and summarizes JSONL events; full streams native output.
codex_output:
  mode: compact
  max_lines_per_message: 40
  color: true

# Agent permissions and context.
agent_permissions: restricted
agent_read_scope: workspace
agent_write_scope: artifact
agent_context_scope: workspace
agent_bash: deny
agent_web: deny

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

func resetConfigOptions() {
	configForce = false
	configPathOverride = ""
}
