package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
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
	out        string
	model      string
	maxSteps   int
	maxRetries int
	fromStage  string
	deepDives  bool
	dryRun     bool
	timeout    time.Duration
}{}

func init() {
	newCmd.Flags().StringVar(&newOptions.out, "out", "", "output directory (default designs/<slug>)")
	newCmd.Flags().StringVar(&newOptions.model, "model", "", "model to use (default config model or opencode/minimax-m2.5-free)")
	newCmd.Flags().IntVar(&newOptions.maxSteps, "max-steps", 0, "per-stage agent step budget (default config max_steps or 8)")
	newCmd.Flags().IntVar(&newOptions.maxRetries, "max-retries", 1, "validation repair attempts per stage")
	newCmd.Flags().StringVar(&newOptions.fromStage, "from-stage", "", "resume from a named stage (default start from the beginning)")
	newCmd.Flags().BoolVar(&newOptions.deepDives, "deep-dives", false, "include the optional deep-dives stage before the diagram")
	newCmd.Flags().BoolVar(&newOptions.dryRun, "dry-run", false, "print the workflow plan without running stages")
	newCmd.Flags().DurationVar(&newOptions.timeout, "timeout", 30*time.Minute, "maximum workflow runtime")
}

func runNew(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(config.DefaultPath())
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
	plan, err := workflow.Plan(workflow.PlanOptions{
		Prompt:           args[0],
		Out:              newOptions.out,
		Model:            firstNonEmpty(newOptions.model, cfg.Model, agent.DefaultModel),
		MaxSteps:         maxSteps,
		MaxRetries:       newOptions.maxRetries,
		FromStage:        newOptions.fromStage,
		IncludeDeepDives: newOptions.deepDives,
	})
	if err != nil {
		return err
	}

	if newOptions.dryRun {
		_, err := fmt.Fprint(cmd.OutOrStdout(), plan.DryRunString())
		return err
	}

	ctx, cancel := context.WithTimeout(cmd.Context(), newOptions.timeout)
	defer cancel()
	return workflow.Run(ctx, plan, workflow.RunOptions{ToolVersion: version.Version})
}

func resetNewOptions() {
	newOptions.out = ""
	newOptions.model = ""
	newOptions.maxSteps = 0
	newOptions.maxRetries = 1
	newOptions.fromStage = ""
	newOptions.deepDives = false
	newOptions.dryRun = false
	newOptions.timeout = 30 * time.Minute
}
