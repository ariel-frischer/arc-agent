package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ariel-frischer/arc-agent/internal/agent"
	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/ariel-frischer/arc-agent/internal/version"
	"github.com/ariel-frischer/arc-agent/internal/workflow"
	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var newCmd = &cobra.Command{
	Use:   "new <prompt>",
	Short: "Create a design workflow workspace",
	Args:  cobra.ExactArgs(1),
	RunE:  runNew,
}

var newOptions = struct {
	out              string
	runner           string
	direct           bool
	agentic          bool
	agent            string
	model            string
	repairModel      string
	maxSteps         int
	maxRetries       int
	fromStage        string
	restart          bool
	deepDives        bool
	renderExcalidraw bool
	agentOut         bool
	quiet            bool
	dryRun           bool
	json             bool
	timeout          time.Duration
	permissions      string
	readScope        string
	writeScope       string
	contextScope     string
	bash             string
	web              string
}{}

func init() {
	newCmd.Flags().StringVar(&newOptions.out, "out", "", "output directory (default designs/<slug>)")
	newCmd.Flags().StringVar(&newOptions.runner, "runner", "auto", "workflow runner: auto, agent, or direct")
	newCmd.Flags().BoolVar(&newOptions.direct, "direct", false, "use direct OpenCode Go structured-output runner")
	newCmd.Flags().BoolVar(&newOptions.agentic, "agentic", false, "use agentic provider CLI runner")
	newCmd.Flags().StringVar(&newOptions.agent, "agent", "", "agent provider: opencode, codex, or claude")
	newCmd.Flags().StringVar(&newOptions.model, "model", "", "model to use (default config model or opencode/minimax-m2.5-free)")
	newCmd.Flags().StringVar(&newOptions.repairModel, "repair-model", "", "model to use for validation repair attempts (default matches generation model)")
	newCmd.Flags().IntVar(&newOptions.maxSteps, "max-steps", 0, "per-stage agent step budget (default config max_steps or 50)")
	newCmd.Flags().IntVar(&newOptions.maxRetries, "max-retries", 2, "retry attempts after validation or retryable provider failures")
	newCmd.Flags().StringVar(&newOptions.fromStage, "from-stage", "", "resume from a named stage (default start from the beginning)")
	newCmd.Flags().BoolVar(&newOptions.restart, "restart", false, "overwrite any existing workflow state and start from requirements")
	newCmd.Flags().BoolVar(&newOptions.deepDives, "deep-dives", false, "include the optional deep-dives stage before the diagram")
	newCmd.Flags().BoolVar(&newOptions.renderExcalidraw, "render-excalidraw", false, "render diagram.excalidraw and diagram.excalidraw.png after workflow completion")
	newCmd.Flags().BoolVar(&newOptions.agentOut, "agent-output", true, "stream agent stdout/stderr while workflow stages run")
	newCmd.Flags().BoolVar(&newOptions.quiet, "quiet", false, "disable agent stdout/stderr while workflow stages run; explicit --agent-output takes precedence")
	newCmd.Flags().BoolVar(&newOptions.dryRun, "dry-run", false, "print the workflow plan without running stages")
	newCmd.Flags().BoolVar(&newOptions.json, "json", false, "print machine-readable dry-run plan")
	newCmd.Flags().DurationVar(&newOptions.timeout, "timeout", 30*time.Minute, "maximum workflow runtime")
	newCmd.Flags().StringVar(&newOptions.permissions, "agent-permissions", "", "agent permission profile: restricted, workspace, or full (default restricted)")
	newCmd.Flags().StringVar(&newOptions.readScope, "agent-read-scope", "", "agent read scope override: workspace, repo, or all")
	newCmd.Flags().StringVar(&newOptions.writeScope, "agent-write-scope", "", "agent write scope override: artifact, workspace, repo, or all")
	newCmd.Flags().StringVar(&newOptions.contextScope, "agent-context-scope", "", "agent project context scope: workspace or cwd (default workspace)")
	newCmd.Flags().StringVar(&newOptions.bash, "agent-bash", "", "agent bash permission override: deny, ask, or allow")
	newCmd.Flags().StringVar(&newOptions.web, "agent-web", "", "agent web permission override: deny, ask, or allow")
}

func runNew(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	cfg, err := config.Load(selectedConfigPath())
	if err != nil {
		return err
	}
	agentName, provider, err := selectedProvider(commandFlagChanged(cmd, "agent"), newOptions.agent, cfg)
	if err != nil {
		return err
	}

	maxSteps := newOptions.maxSteps
	if maxSteps <= 0 {
		maxSteps = cfg.MaxSteps
	}
	maxRetries := newOptions.maxRetries
	if !commandFlagChanged(cmd, "max-retries") && cfg.MaxRetries != 0 {
		maxRetries = cfg.MaxRetries
	}
	deepDives := cfg.DeepDives
	if commandFlagChanged(cmd, "deep-dives") {
		deepDives = newOptions.deepDives
	}
	renderExcalidraw := cfg.NewRenderExcalidraw
	if commandFlagChanged(cmd, "render-excalidraw") {
		renderExcalidraw = newOptions.renderExcalidraw
	}
	output := newOptions.out
	if output == "" && cfg.OutputDir != "" {
		output = filepath.Join(cfg.OutputDir, workflow.Slugify(args[0]))
	}
	timeout := newOptions.timeout
	if !commandFlagChanged(cmd, "timeout") && cfg.Timeout > 0 {
		timeout = cfg.Timeout
	}
	agentOutput := config.BoolVal(cfg.AgentOutput, true)
	if commandFlagChanged(cmd, "quiet") && newOptions.quiet {
		agentOutput = false
	}
	if commandFlagChanged(cmd, "agent-output") {
		agentOutput = newOptions.agentOut
	}
	repo, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("resolving repo directory: %w", err)
	}
	accessPolicy, err := agent.ResolveAccessPolicy(agent.AccessPolicyOptions{
		Profile:    selectedNewAgentPermissionProfile(cmd, agentName, cfg),
		ReadScope:  agent.AccessScope(firstFlagOrConfig(cmd, "agent-read-scope", newOptions.readScope, cfg.AgentReadScope)),
		WriteScope: agent.AccessScope(firstFlagOrConfig(cmd, "agent-write-scope", newOptions.writeScope, cfg.AgentWriteScope)),
		Bash:       agent.PermissionAction(firstFlagOrConfig(cmd, "agent-bash", newOptions.bash, cfg.AgentBash)),
		Web:        agent.PermissionAction(firstFlagOrConfig(cmd, "agent-web", newOptions.web, cfg.AgentWeb)),
		Repo:       repo,
	})
	if err != nil {
		return err
	}
	runner, model, runnerNote, err := selectedNewRunnerAndModel(cmd, cfg, output)
	if err != nil {
		return err
	}
	if runner == workflow.DirectRunnerName && !commandFlagChanged(cmd, "max-retries") && maxRetries < workflow.DefaultDirectMaxRetries {
		maxRetries = workflow.DefaultDirectMaxRetries
	}
	plan, err := workflow.Plan(workflow.PlanOptions{
		Prompt:           args[0],
		Out:              output,
		Runner:           runner,
		AgentName:        agentName,
		AgentCommand:     agent.EffectiveProviderCommand(provider, cfg.AgentCommand),
		Model:            model,
		RepairModel:      firstNonEmpty(newOptions.repairModel, cfg.RepairModel),
		MaxSteps:         maxSteps,
		MaxRetries:       maxRetries,
		FromStage:        newOptions.fromStage,
		Restart:          newOptions.restart,
		IncludeDeepDives: deepDives,
		RenderExcalidraw: renderExcalidraw,
		ExcalidrawImageOptions: arcagent.ExcalidrawImageRenderOptions{
			Exporter: cfg.ExcalidrawExporter,
			Command:  cfg.ExcalidrawExportCommand,
			Scale:    cfg.ExcalidrawExportScale,
			Theme:    cfg.ExcalidrawTheme,
		},
		AgentOutput:  config.BoolPtr(agentOutput),
		AccessPolicy: accessPolicy,
		AgentContextScope: agent.ContextScope(firstFlagOrConfig(
			cmd,
			"agent-context-scope",
			newOptions.contextScope,
			cfg.AgentContextScope,
		)),
		CodexOutput: codexOutputOptions(cfg.CodexOutput),
		CleanOutput: cleanOutputOptions(cfg.Cclean),
	})
	if err != nil {
		return err
	}

	if newOptions.dryRun {
		if runnerNote != "" && !newOptions.json {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s\n", runnerNote); err != nil {
				return err
			}
		}
		if newOptions.json {
			return writeNewDryRunJSON(cmd, newDryRunJSONPlan(plan, timeout))
		}
		if _, err := fmt.Fprint(cmd.OutOrStdout(), plan.DryRunString()); err != nil {
			return err
		}
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "timeout: %s\n", timeout)
		return err
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
	defer cancel()
	if runnerNote != "" {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s\n", runnerNote); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "runner: %s\nagent: %s\ncommand: %s\nmodel: %s\nrepair_model: %s\nagent_output: %t\n", plan.Runner, plan.AgentName, plan.AgentCommand, plan.Model, plan.RepairModel, plan.AgentOutput); err != nil {
		return err
	}
	runOptions := workflow.RunOptions{ToolVersion: version.DisplayVersion(), Output: cmd.OutOrStdout()}
	if plan.Runner == workflow.DirectRunnerName {
		apiKey, err := ensureDirectRunnerAPIKey(cmd, plan.Workspace)
		if err != nil {
			return err
		}
		runOptions.Runner = workflow.NewDirectRunner(workflow.DirectRunnerOptions{
			APIKey:               apiKey,
			Timeout:              timeout,
			Thinking:             cfg.DirectThinking,
			ThinkingBudgetTokens: cfg.DirectThinkingBudgetTokens,
		})
	}
	return workflow.Run(ctx, plan, runOptions)
}

func ensureDirectRunnerAPIKey(cmd *cobra.Command, workDir string) (string, error) {
	apiKey, err := workflow.DirectRunnerAPIKey("", workDir)
	if err == nil {
		return apiKey, nil
	}
	if !errors.Is(err, workflow.ErrDirectAPIKeyMissing) {
		return "", err
	}

	if _, writeErr := fmt.Fprint(cmd.OutOrStdout(), "OpenCode Go API key not found. Paste API key: "); writeErr != nil {
		return "", writeErr
	}
	line, readErr := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if readErr != nil {
		return "", fmt.Errorf("reading OpenCode Go API key: %w", readErr)
	}
	apiKey = strings.TrimSpace(line)
	if apiKey == "" {
		return "", fmt.Errorf("OpenCode Go API key cannot be empty")
	}

	secretsPath := config.DefaultSecretsPath()
	secrets, err := config.LoadSecrets(secretsPath)
	if err != nil {
		return "", err
	}
	secrets.OpenCodeGoAPIKey = apiKey
	if err := config.SaveSecrets(secrets, secretsPath); err != nil {
		return "", err
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Saved OpenCode Go API key to %s\n", secretsPath); err != nil {
		return "", err
	}
	return apiKey, nil
}

func commandFlagChanged(cmd *cobra.Command, name string) bool {
	if flag := cmd.Flags().Lookup(name); flag != nil {
		return flag.Changed
	}
	return false
}

func resetNewOptions() {
	configPathOverride = ""
	resetFlagChanged(newCmd.Flags())
	newOptions.out = ""
	newOptions.runner = "auto"
	newOptions.direct = false
	newOptions.agentic = false
	newOptions.agent = ""
	newOptions.model = ""
	newOptions.repairModel = ""
	newOptions.maxSteps = 0
	newOptions.maxRetries = 2
	newOptions.fromStage = ""
	newOptions.restart = false
	newOptions.deepDives = false
	newOptions.renderExcalidraw = false
	newOptions.agentOut = true
	newOptions.quiet = false
	newOptions.dryRun = false
	newOptions.json = false
	newOptions.timeout = 30 * time.Minute
	newOptions.permissions = ""
	newOptions.readScope = ""
	newOptions.writeScope = ""
	newOptions.contextScope = ""
	newOptions.bash = ""
	newOptions.web = ""
}

func selectedNewRunnerAndModel(cmd *cobra.Command, cfg *config.Config, output string) (string, string, string, error) {
	runner, explicitRunner, err := selectedNewRunner(cmd, cfg)
	if err != nil {
		return "", "", "", err
	}
	modelExplicit := commandFlagChanged(cmd, "model") || strings.TrimSpace(cfg.Model) != ""
	model := firstNonEmpty(newOptions.model, cfg.Model)

	switch runner {
	case workflow.DirectRunnerName:
		if model == "" {
			model = workflow.DefaultDirectModel
		}
		if !workflow.DirectModelSupportsJSONSchema(model) {
			return "", "", "", workflow.UnsupportedDirectModelError(model)
		}
		return workflow.DirectRunnerName, model, "", nil
	case "agent":
		return "agent", firstNonEmpty(model, agent.DefaultModel), "", nil
	case "auto":
		if model == "" {
			model = workflow.DefaultDirectModel
		}
		if !workflow.DirectModelSupportsJSONSchema(model) {
			return "agent", firstNonEmpty(newOptions.model, cfg.Model, agent.DefaultModel), fmt.Sprintf("runner auto selected agent: model %s does not support direct strict JSON schema", model), nil
		}
		if _, err := workflow.DirectRunnerAPIKey("", output); err == nil {
			return workflow.DirectRunnerName, model, "runner auto selected direct: OpenCode Go API key found", nil
		} else if !errors.Is(err, workflow.ErrDirectAPIKeyMissing) {
			return "", "", "", err
		}
		if !modelExplicit {
			model = agent.DefaultModel
		}
		return "agent", model, "runner auto selected agent: OpenCode Go API key not found", nil
	default:
		if explicitRunner {
			return "", "", "", fmt.Errorf("unknown runner %q (valid runners: auto, agent, direct)", runner)
		}
		return "", "", "", fmt.Errorf("unknown runner %q", runner)
	}
}

func selectedNewRunner(cmd *cobra.Command, cfg *config.Config) (string, bool, error) {
	direct := commandFlagChanged(cmd, "direct") && newOptions.direct
	agentic := commandFlagChanged(cmd, "agentic") && newOptions.agentic
	runnerChanged := commandFlagChanged(cmd, "runner")
	if direct && agentic {
		return "", true, fmt.Errorf("--direct and --agentic cannot be used together")
	}
	if direct && runnerChanged && newOptions.runner != workflow.DirectRunnerName {
		return "", true, fmt.Errorf("--direct cannot be combined with --runner %s", newOptions.runner)
	}
	if agentic && runnerChanged && newOptions.runner != "agent" {
		return "", true, fmt.Errorf("--agentic cannot be combined with --runner %s", newOptions.runner)
	}
	if direct {
		return workflow.DirectRunnerName, true, nil
	}
	if agentic {
		return "agent", true, nil
	}
	if runnerChanged {
		return newOptions.runner, true, nil
	}
	if cfg != nil && strings.TrimSpace(cfg.Runner) != "" {
		return strings.TrimSpace(cfg.Runner), false, nil
	}
	return "auto", false, nil
}

func resetFlagChanged(flags *pflag.FlagSet) {
	flags.VisitAll(func(flag *pflag.Flag) {
		flag.Changed = false
	})
}

func firstFlagOrConfig(cmd *cobra.Command, name string, flagValue string, configValue string) string {
	if commandFlagChanged(cmd, name) {
		return flagValue
	}
	return configValue
}

func selectedNewAgentPermissionProfile(cmd *cobra.Command, agentName agent.Name, cfg *config.Config) agent.PermissionProfile {
	profile := firstFlagOrConfig(cmd, "agent-permissions", newOptions.permissions, cfg.AgentPermissions)
	if profile != "" {
		return agent.PermissionProfile(profile)
	}
	return agent.PermissionProfileFull
}

type newDryRunJSON struct {
	Prompt           string               `json:"prompt"`
	Workspace        string               `json:"workspace"`
	Slug             string               `json:"slug"`
	Runner           string               `json:"runner"`
	Agent            newDryRunAgentJSON   `json:"agent"`
	AgentCommand     string               `json:"agent_command"`
	Model            string               `json:"model"`
	RepairModel      string               `json:"repair_model"`
	MaxSteps         int                  `json:"max_steps"`
	MaxRetries       int                  `json:"max_retries"`
	FromStage        string               `json:"from_stage,omitempty"`
	Restart          bool                 `json:"restart"`
	IncludeDeepDives bool                 `json:"include_deep_dives"`
	RenderExcalidraw bool                 `json:"render_excalidraw"`
	AgentOutput      bool                 `json:"agent_output"`
	AccessPolicy     newDryRunAccessJSON  `json:"access_policy"`
	ContextScope     string               `json:"agent_context_scope"`
	Timeout          string               `json:"timeout"`
	Stages           []newDryRunStageJSON `json:"stages"`
}

type newDryRunAgentJSON struct {
	Name        string `json:"name"`
	Command     string `json:"command"`
	Model       string `json:"model"`
	RepairModel string `json:"repair_model"`
	MaxSteps    int    `json:"max_steps"`
}

type newDryRunAccessJSON struct {
	Profile    string `json:"profile"`
	ReadScope  string `json:"read_scope"`
	WriteScope string `json:"write_scope"`
	Bash       string `json:"bash"`
	Web        string `json:"web"`
}

type newDryRunStageJSON struct {
	Name           string   `json:"name"`
	Artifact       string   `json:"artifact"`
	Dependencies   []string `json:"dependencies,omitempty"`
	AgentGenerated bool     `json:"agent_generated"`
}

func newDryRunJSONPlan(plan workflow.PlanResult, timeout time.Duration) newDryRunJSON {
	stages := make([]newDryRunStageJSON, 0, len(plan.Stages))
	for _, stage := range plan.Stages {
		stages = append(stages, newDryRunStageJSON{
			Name:           string(stage.Name),
			Artifact:       stage.ArtifactPath,
			Dependencies:   stageDependencyStrings(stage.Dependencies),
			AgentGenerated: stage.AgentGenerated,
		})
	}
	return newDryRunJSON{
		Prompt:    plan.Prompt,
		Workspace: plan.Workspace,
		Slug:      plan.Slug,
		Runner:    plan.Runner,
		Agent: newDryRunAgentJSON{
			Name:        string(plan.AgentName),
			Command:     plan.CommandLine(plan.Prompt, plan.Model),
			Model:       plan.Model,
			RepairModel: plan.RepairModel,
			MaxSteps:    plan.MaxSteps,
		},
		AgentCommand:     plan.AgentCommand,
		Model:            plan.Model,
		RepairModel:      plan.RepairModel,
		MaxSteps:         plan.MaxSteps,
		MaxRetries:       plan.MaxRetries,
		FromStage:        string(plan.FromStage),
		Restart:          plan.Restart,
		IncludeDeepDives: plan.IncludeDeepDives,
		RenderExcalidraw: plan.RenderExcalidraw,
		AgentOutput:      plan.AgentOutput,
		AccessPolicy: newDryRunAccessJSON{
			Profile:    string(plan.AccessPolicy.Profile),
			ReadScope:  string(plan.AccessPolicy.ReadScope),
			WriteScope: string(plan.AccessPolicy.WriteScope),
			Bash:       string(plan.AccessPolicy.Bash),
			Web:        string(plan.AccessPolicy.Web),
		},
		ContextScope: string(plan.AgentContextScope),
		Timeout:      timeout.String(),
		Stages:       stages,
	}
}

func stageDependencyStrings(dependencies []workflow.StageName) []string {
	if len(dependencies) == 0 {
		return nil
	}
	names := make([]string, 0, len(dependencies))
	for _, dependency := range dependencies {
		names = append(names, string(dependency))
	}
	return names
}

func writeNewDryRunJSON(cmd *cobra.Command, plan newDryRunJSON) error {
	encoder := json.NewEncoder(cmd.OutOrStdout())
	encoder.SetIndent("", "  ")
	return encoder.Encode(plan)
}
