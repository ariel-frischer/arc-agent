package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
	"gitlab.com/ariel-frischer/arc-agent/internal/config"
	"gitlab.com/ariel-frischer/arc-agent/internal/version"
	"gitlab.com/ariel-frischer/arc-agent/internal/workflow"
)

var newCmd = &cobra.Command{
	Use:   "new <prompt>",
	Short: "Create a design workflow workspace",
	Args:  cobra.ExactArgs(1),
	RunE:  runNew,
}

var newOptions = struct {
	out         string
	model       string
	repairModel string
	maxSteps    int
	maxRetries  int
	fromStage   string
	restart     bool
	deepDives   bool
	agentOut    bool
	quiet       bool
	dryRun      bool
	json        bool
	timeout     time.Duration
}{}

func init() {
	newCmd.Flags().StringVar(&newOptions.out, "out", "", "output directory (default designs/<slug>)")
	newCmd.Flags().StringVar(&newOptions.model, "model", "", "model to use (default config model or opencode/minimax-m2.5-free)")
	newCmd.Flags().StringVar(&newOptions.repairModel, "repair-model", "", "model to use for validation repair attempts (default matches generation model)")
	newCmd.Flags().IntVar(&newOptions.maxSteps, "max-steps", 0, "per-stage agent step budget (default config max_steps or 50)")
	newCmd.Flags().IntVar(&newOptions.maxRetries, "max-retries", 2, "validation repair attempts per stage")
	newCmd.Flags().StringVar(&newOptions.fromStage, "from-stage", "", "resume from a named stage (default start from the beginning)")
	newCmd.Flags().BoolVar(&newOptions.restart, "restart", false, "overwrite any existing workflow state and start from requirements")
	newCmd.Flags().BoolVar(&newOptions.deepDives, "deep-dives", false, "include the optional deep-dives stage before the diagram")
	newCmd.Flags().BoolVar(&newOptions.agentOut, "agent-output", true, "stream agent stdout/stderr while workflow stages run")
	newCmd.Flags().BoolVar(&newOptions.quiet, "quiet", false, "disable agent stdout/stderr while workflow stages run; explicit --agent-output takes precedence")
	newCmd.Flags().BoolVar(&newOptions.dryRun, "dry-run", false, "print the workflow plan without running stages")
	newCmd.Flags().BoolVar(&newOptions.json, "json", false, "print machine-readable dry-run plan")
	newCmd.Flags().DurationVar(&newOptions.timeout, "timeout", 30*time.Minute, "maximum workflow runtime")
}

func runNew(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	cfg, err := config.Load(selectedConfigPath())
	if err != nil {
		return err
	}
	if cfg.AgentPreset != "" && cfg.AgentPreset != agent.DefaultPreset {
		return fmt.Errorf("unsupported agent_preset %q (supported: %s)", cfg.AgentPreset, agent.DefaultPreset)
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
	plan, err := workflow.Plan(workflow.PlanOptions{
		Prompt:           args[0],
		Out:              output,
		AgentCommand:     firstNonEmpty(cfg.AgentCommand, agent.DefaultCommand),
		Model:            firstNonEmpty(newOptions.model, cfg.Model, agent.DefaultModel),
		RepairModel:      firstNonEmpty(newOptions.repairModel, cfg.RepairModel),
		MaxSteps:         maxSteps,
		MaxRetries:       maxRetries,
		FromStage:        newOptions.fromStage,
		Restart:          newOptions.restart,
		IncludeDeepDives: deepDives,
		AgentOutput:      config.BoolPtr(agentOutput),
	})
	if err != nil {
		return err
	}

	if newOptions.dryRun {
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
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "agent: %s\nmodel: %s\nrepair_model: %s\nagent_output: %t\n", plan.AgentCommand, plan.Model, plan.RepairModel, plan.AgentOutput); err != nil {
		return err
	}
	return workflow.Run(ctx, plan, workflow.RunOptions{ToolVersion: version.Version, Output: cmd.OutOrStdout()})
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
	newOptions.model = ""
	newOptions.repairModel = ""
	newOptions.maxSteps = 0
	newOptions.maxRetries = 2
	newOptions.fromStage = ""
	newOptions.restart = false
	newOptions.deepDives = false
	newOptions.agentOut = true
	newOptions.quiet = false
	newOptions.dryRun = false
	newOptions.json = false
	newOptions.timeout = 30 * time.Minute
}

func resetFlagChanged(flags *pflag.FlagSet) {
	flags.VisitAll(func(flag *pflag.Flag) {
		flag.Changed = false
	})
}

type newDryRunJSON struct {
	Prompt           string               `json:"prompt"`
	Workspace        string               `json:"workspace"`
	Slug             string               `json:"slug"`
	AgentCommand     string               `json:"agent_command"`
	Model            string               `json:"model"`
	RepairModel      string               `json:"repair_model"`
	MaxSteps         int                  `json:"max_steps"`
	MaxRetries       int                  `json:"max_retries"`
	FromStage        string               `json:"from_stage,omitempty"`
	Restart          bool                 `json:"restart"`
	IncludeDeepDives bool                 `json:"include_deep_dives"`
	AgentOutput      bool                 `json:"agent_output"`
	Timeout          string               `json:"timeout"`
	Stages           []newDryRunStageJSON `json:"stages"`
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
		Prompt:           plan.Prompt,
		Workspace:        plan.Workspace,
		Slug:             plan.Slug,
		AgentCommand:     plan.AgentCommand,
		Model:            plan.Model,
		RepairModel:      plan.RepairModel,
		MaxSteps:         plan.MaxSteps,
		MaxRetries:       plan.MaxRetries,
		FromStage:        string(plan.FromStage),
		Restart:          plan.Restart,
		IncludeDeepDives: plan.IncludeDeepDives,
		AgentOutput:      plan.AgentOutput,
		Timeout:          timeout.String(),
		Stages:           stages,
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
