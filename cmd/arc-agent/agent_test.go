package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
	"gitlab.com/ariel-frischer/arc-agent/internal/config"
)

func TestAgentRunDryRunUsesConfiguredAgentCommand(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	writeCLIFile(t, filepath.Join(configDir, "arc-agent", "config.yaml"), "agent_command: opencode-wrapper\n")

	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}
	if !strings.Contains(output, "command: opencode-wrapper run -m opencode/minimax-m2.5-free ") {
		t.Fatalf("output %q missing configured agent command", output)
	}
}

func TestAgentRunDryRunUsesSelectedConfigPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{Model: "custom/model", MaxSteps: 9}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}

	for _, want := range []string{"-m custom/model", "Use at most 9 agent steps"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestAgentRunDryRunUsesCodexProvider(t *testing.T) {
	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"--agent", "codex",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}
	if !strings.HasPrefix(output, "provider: codex\ncommand: codex exec ") {
		t.Fatalf("output %q missing codex exec command", output)
	}
	if !strings.Contains(output, " --json ") {
		t.Fatalf("output %q missing default codex --json flag", output)
	}
}

func TestAgentRunFormatsCodexCompactOutput(t *testing.T) {
	var output bytes.Buffer
	formatter := agent.NewCodexFormatterWriterWithOptions(agent.CodexFormatterOptions{
		Writer:       &output,
		ColorEnabled: false,
	})
	_, err := formatter.Write([]byte(`{"type":"item.completed","item":{"type":"agent_message","text":"created artifact"}}` + "\n"))
	if err != nil {
		t.Fatalf("formatting codex output: %v", err)
	}
	formatter.Flush()

	got := output.String()
	if !strings.Contains(got, "Agent message:") || !strings.Contains(got, "created artifact") {
		t.Fatalf("output %q missing formatted codex message", got)
	}
	if strings.Contains(got, `"item.completed"`) {
		t.Fatalf("output %q should not contain raw codex JSONL", got)
	}
}

func TestAgentRunDryRunUsesClaudeProvider(t *testing.T) {
	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"--agent", "claude",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}
	if !strings.HasPrefix(output, "provider: claude\ncommand: claude -p ") {
		t.Fatalf("output %q missing claude -p command", output)
	}
}

func TestAgentRunDryRunUsesConfiguredWorkDirAndTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	workDir := t.TempDir()
	if err := config.Save(&config.Config{
		WorkDir: workDir,
		Timeout: 45 * time.Minute,
	}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}

	for _, want := range []string{"workdir: " + workDir, "context_scope: workspace", "timeout: 45m0s"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
}

func TestAgentRunFlagsOverrideConfiguredWorkDirAndTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	configWorkDir := filepath.Join(t.TempDir(), "config-work")
	flagWorkDir := filepath.Join(t.TempDir(), "flag-work")
	if err := config.Save(&config.Config{
		WorkDir: configWorkDir,
		Timeout: 45 * time.Minute,
	}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"--workdir", flagWorkDir,
		"--timeout", "12m",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}

	for _, want := range []string{"workdir: " + flagWorkDir, "context_scope: workspace", "timeout: 12m0s"} {
		if !strings.Contains(output, want) {
			t.Fatalf("output %q missing %q", output, want)
		}
	}
	if strings.Contains(output, configWorkDir) || strings.Contains(output, "45m0s") {
		t.Fatalf("output %q unexpectedly used configured workdir or timeout", output)
	}
}

func TestAgentRunDryRunKeepsUnsetWorkDirAndDefaultTimeout(t *testing.T) {
	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}
	if strings.Contains(output, "workdir:") {
		t.Fatalf("output %q unexpectedly included workdir", output)
	}
	if !strings.Contains(output, "timeout: 30m0s") {
		t.Fatalf("output %q missing default timeout", output)
	}
	if !strings.Contains(output, "context_scope: workspace") {
		t.Fatalf("output %q missing default context scope", output)
	}
}

func TestAgentRunContextScopeFlagOverridesConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-config.yaml")
	if err := config.Save(&config.Config{AgentContextScope: "cwd"}, path); err != nil {
		t.Fatalf("saving config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", path)

	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"--agent-context-scope", "workspace",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}
	if !strings.Contains(output, "context_scope: workspace") {
		t.Fatalf("output %q missing flag context scope", output)
	}
}

func TestAgentRunConfigFlagBeatsEnvironmentPath(t *testing.T) {
	envPath := filepath.Join(t.TempDir(), "env-config.yaml")
	flagPath := filepath.Join(t.TempDir(), "flag-config.yaml")
	if err := config.Save(&config.Config{Model: "env/model"}, envPath); err != nil {
		t.Fatalf("saving env config: %v", err)
	}
	if err := config.Save(&config.Config{Model: "flag/model"}, flagPath); err != nil {
		t.Fatalf("saving flag config: %v", err)
	}
	t.Setenv("ARC_AGENT_CONFIG", envPath)
	configPathOverride = flagPath
	t.Cleanup(func() { configPathOverride = "" })

	output, err := executeAgentRunForTest([]string{
		"--dry-run",
		"Design chat",
	})
	if err != nil {
		t.Fatalf("agent run dry-run: %v", err)
	}
	if !strings.Contains(output, "-m flag/model") {
		t.Fatalf("output %q missing flag config model", output)
	}
	if strings.Contains(output, "env/model") {
		t.Fatalf("output %q unexpectedly used env config model", output)
	}
}

func TestAgentDoctorUsesConfiguredAgentCommand(t *testing.T) {
	binDir := t.TempDir()
	writeFakeOpenCode(t, filepath.Join(binDir, "opencode-wrapper"), "opencode-wrapper 1.2.3")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(config.EnvConfigPath, "")
	t.Setenv(config.EnvAgentCommand, "")

	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	writeCLIFile(t, filepath.Join(configDir, "arc-agent", "config.yaml"), "agent_command: opencode-wrapper\n")

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	if err := runAgentDoctor(cmd, nil); err != nil {
		t.Fatalf("agent doctor: %v", err)
	}
	if !strings.Contains(output.String(), "command: opencode-wrapper") {
		t.Fatalf("output %q missing configured agent command", output.String())
	}
}

func TestAgentDoctorReportsMissingRenderDependencies(t *testing.T) {
	binDir := t.TempDir()
	writeFakeOpenCode(t, filepath.Join(binDir, "opencode"), "opencode 1.2.3")
	t.Setenv("PATH", binDir)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv(config.EnvConfigPath, "")
	t.Setenv(config.EnvAgentCommand, "")

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	if err := runAgentDoctor(cmd, nil); err != nil {
		t.Fatalf("agent doctor: %v", err)
	}

	rendered := output.String()
	for _, want := range []string{
		"render formats: markdown, mermaid, excalidraw",
		"render dependency mmdc: missing",
		"enables: svg, png, excalidraw SVG layout",
		"install: npm install -g @mermaid-js/mermaid-cli",
		"render dependency excalirender: missing",
		"enables: excalidraw-svg, excalidraw-png",
		"install: curl -fsSL https://raw.githubusercontent.com/JonRC/excalirender/main/install.sh | sh",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("output %q missing %q", rendered, want)
		}
	}
}

func TestAgentDoctorReportsRenderDependencyVersions(t *testing.T) {
	binDir := t.TempDir()
	writeFakeOpenCode(t, filepath.Join(binDir, "opencode"), "opencode 1.2.3")
	writeVersionCommand(t, filepath.Join(binDir, "mmdc"), "10.9.1")
	writeVersionCommand(t, filepath.Join(binDir, "excalirender"), "excalirender 0.4.0")
	t.Setenv("PATH", binDir)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv(config.EnvConfigPath, "")
	t.Setenv(config.EnvAgentCommand, "")

	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	if err := runAgentDoctor(cmd, nil); err != nil {
		t.Fatalf("agent doctor: %v", err)
	}

	rendered := output.String()
	for _, want := range []string{
		"render dependency mmdc: available (10.9.1)",
		"render dependency excalirender: available (excalirender 0.4.0)",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("output %q missing %q", rendered, want)
		}
	}
}

func writeFakeOpenCode(t *testing.T, path string, version string) {
	t.Helper()
	writeCLIFile(t, path, `#!/bin/sh
case "$1" in
  --version) echo "`+version+`" ;;
  models) echo "opencode/minimax-m2.5-free" ;;
  *) exit 2 ;;
esac
`)
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatalf("chmod fake opencode: %v", err)
	}
}

func writeVersionCommand(t *testing.T, path string, version string) {
	t.Helper()
	writeCLIFile(t, path, `#!/bin/sh
case "$1" in
  --version) echo "`+version+`" ;;
  *) exit 2 ;;
esac
`)
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatalf("chmod fake version command: %v", err)
	}
}

func TestAgentDoctorUsesSelectedProviderWithFakeBinary(t *testing.T) {
	tests := map[string]string{
		"codex":  "codex 1.2.3",
		"claude": "claude 4.5.6",
	}

	for provider, version := range tests {
		t.Run(provider, func(t *testing.T) {
			binDir := t.TempDir()
			writeCLIFile(t, filepath.Join(binDir, provider), "#!/bin/sh\necho \""+version+"\"\n")
			if err := os.Chmod(filepath.Join(binDir, provider), 0o755); err != nil {
				t.Fatalf("chmod fake provider: %v", err)
			}
			t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())

			var output bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetContext(context.Background())
			cmd.Flags().AddFlagSet(agentDoctorCmd.Flags())
			cmd.SetOut(&output)
			cmd.SetErr(&output)

			resetAgentRunOptions()
			resetFlagChanged(agentDoctorCmd.Flags())
			flags := agentDoctorCmd.Flags()
			if err := flags.Parse([]string{"--agent", provider}); err != nil {
				t.Fatalf("parsing flags: %v", err)
			}
			if err := runAgentDoctor(cmd, nil); err != nil {
				t.Fatalf("agent doctor: %v", err)
			}
			for _, want := range []string{"agent: " + provider, "command: " + provider, "version: " + version} {
				if !strings.Contains(output.String(), want) {
					t.Fatalf("output %q missing %q", output.String(), want)
				}
			}
		})
	}
}

func executeAgentRunForTest(args []string) (string, error) {
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	cmd.Flags().AddFlagSet(agentRunCmd.Flags())
	cmd.SetOut(&output)
	cmd.SetErr(&output)

	resetAgentRunOptions()
	flags := agentRunCmd.Flags()
	_ = flags.Parse(args)
	remaining := flags.Args()
	err := runAgentRun(cmd, remaining)
	return output.String(), err
}

func resetAgentRunOptions() {
	agentRunOptions.agent = ""
	agentRunOptions.model = ""
	agentRunOptions.workDir = ""
	agentRunOptions.contextScope = ""
	agentRunOptions.quiet = true
	agentRunOptions.dryRun = false
	agentRunOptions.maxSteps = 0
	agentRunOptions.timeout = 30 * time.Minute
	_ = agentRunCmd.Flags().Set("agent", "")
	_ = agentRunCmd.Flags().Set("model", "")
	_ = agentRunCmd.Flags().Set("workdir", "")
	_ = agentRunCmd.Flags().Set("agent-context-scope", "")
	_ = agentRunCmd.Flags().Set("quiet", "true")
	_ = agentRunCmd.Flags().Set("dry-run", "false")
	_ = agentRunCmd.Flags().Set("max-steps", "0")
	_ = agentRunCmd.Flags().Set("timeout", "30m")
	resetFlagChanged(agentRunCmd.Flags())
}
