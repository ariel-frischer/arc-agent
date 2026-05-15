package workflow

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

type AgentRunner interface {
	Run(ctx context.Context, prompt string, opts agent.RunOptions) error
}

type OpenCodeRunner struct {
	OpenCode agent.OpenCode
}

type RunOptions struct {
	Runner      AgentRunner
	ToolVersion string
}

func (r OpenCodeRunner) Run(ctx context.Context, prompt string, opts agent.RunOptions) error {
	runner := r.OpenCode
	if runner.Command == "" {
		runner = agent.NewOpenCode()
	}
	cmd := runner.BuildCommand(ctx, prompt, opts)
	return cmd.Run()
}

func Run(ctx context.Context, plan PlanResult, opts RunOptions) error {
	runner := opts.Runner
	if runner == nil {
		runner = OpenCodeRunner{OpenCode: agent.NewOpenCode()}
	}
	if err := os.MkdirAll(plan.Workspace, 0o755); err != nil {
		return fmt.Errorf("creating workspace %s: %w", plan.Workspace, err)
	}

	manifest, err := initializeOrLoadManifest(plan, opts.ToolVersion)
	if err != nil {
		return err
	}
	if err := validateResumePrerequisites(plan, manifest); err != nil {
		return err
	}
	if err := savePlanManifest(plan, manifest); err != nil {
		return err
	}

	for _, stage := range runnableStages(plan) {
		if plan.AgentOutput {
			fmt.Printf("stage: %s -> %s\n", stage.Name, stage.ArtifactPath)
		}
		if err := runStage(ctx, plan, runner, stage, &manifest); err != nil {
			return err
		}
	}
	return renderCompletedWorkspace(plan.Workspace)
}

func renderCompletedWorkspace(workspace string) error {
	if err := arcagent.RenderMarkdown(workspace); err != nil {
		return fmt.Errorf("rendering markdown: %w", err)
	}
	if err := arcagent.RenderMermaid(workspace); err != nil {
		return fmt.Errorf("rendering mermaid: %w", err)
	}
	return nil
}

func initializeOrLoadManifest(plan PlanResult, toolVersion string) (arcagent.Manifest, error) {
	path := filepath.Join(plan.Workspace, arcagent.ManifestFilename)
	if plan.FromStage != "" {
		manifest, err := LoadManifest(path)
		if err != nil {
			return arcagent.Manifest{}, fmt.Errorf("loading resume manifest: %w", err)
		}
		return manifest, nil
	}
	return NewManifest(ManifestOptions{
		Prompt:      plan.Prompt,
		Slug:        plan.Slug,
		ToolVersion: toolVersion,
		Model:       plan.Model,
		MaxSteps:    plan.MaxSteps,
		Stages:      plan.Stages,
	}), nil
}

func runnableStages(plan PlanResult) []StageDefinition {
	stages := make([]StageDefinition, 0, len(plan.Stages))
	started := plan.FromStage == ""
	for _, stage := range plan.Stages {
		if stage.Name == StageManifest || stage.Name == StageAssemble {
			continue
		}
		if !started && stage.Name == plan.FromStage {
			started = true
		}
		if started {
			stages = append(stages, stage)
		}
	}
	return stages
}

func validateResumePrerequisites(plan PlanResult, manifest arcagent.Manifest) error {
	if plan.FromStage == "" {
		return nil
	}
	stage, ok := FindStage(plan.FromStage)
	if !ok {
		return fmt.Errorf("unknown resume stage %q", plan.FromStage)
	}
	for _, dependency := range stage.Dependencies {
		if dependency == StageManifest {
			continue
		}
		if err := validateResumeDependency(plan.Workspace, manifest, dependency); err != nil {
			return err
		}
	}
	return nil
}

func validateResumeDependency(workspace string, manifest arcagent.Manifest, dependency StageName) error {
	status, err := StageStatus(manifest, dependency)
	if err != nil {
		return fmt.Errorf("checking resume dependency %s: %w", dependency, err)
	}
	if status != StageStatusComplete {
		return fmt.Errorf("resume requires prior stage %s to be complete in manifest (status: %s)", dependency, status)
	}
	stage, ok := FindStage(dependency)
	if !ok {
		return fmt.Errorf("unknown resume dependency %q", dependency)
	}
	return validateGeneratedArtifact(workspace, stage)
}

func runStage(
	ctx context.Context,
	plan PlanResult,
	runner AgentRunner,
	stage StageDefinition,
	manifest *arcagent.Manifest,
) error {
	if err := SetStageRunning(manifest, stage.Name); err != nil {
		return err
	}
	if err := savePlanManifest(plan, *manifest); err != nil {
		return err
	}

	if err := executeStageWithRepair(ctx, plan, runner, stage); err != nil {
		result := arcagent.ValidationResult{
			Status:   arcagent.ValidationFail,
			Artifact: stage.ArtifactPath,
			Rule:     "stage_execution",
			Message:  err.Error(),
		}
		_ = SetStageFailed(manifest, stage.Name, result)
		_ = savePlanManifest(plan, *manifest)
		return err
	}

	result := arcagent.ValidationResult{Status: arcagent.ValidationPass, Artifact: stage.ArtifactPath}
	if err := SetStageComplete(manifest, stage.Name, result); err != nil {
		return err
	}
	if err := savePlanManifest(plan, *manifest); err != nil {
		return err
	}
	return validateAcceptedStage(plan.Workspace, stage)
}

func executeStageWithRepair(
	ctx context.Context,
	plan PlanResult,
	runner AgentRunner,
	stage StageDefinition,
) error {
	for attempt := 0; attempt <= plan.MaxRetries; attempt++ {
		prompt, err := stagePromptForAttempt(stage, plan, attempt)
		if err != nil {
			return err
		}
		if err := runner.Run(ctx, prompt, agent.RunOptions{
			Model:    plan.Model,
			WorkDir:  plan.Workspace,
			Quiet:    !plan.AgentOutput,
			MaxSteps: plan.MaxSteps,
		}); err != nil {
			return fmt.Errorf("running %s stage: %w", stage.Name, err)
		}
		if err := validateGeneratedArtifact(plan.Workspace, stage); err == nil {
			return nil
		} else if attempt == plan.MaxRetries {
			return err
		}
	}
	return nil
}

func stagePromptForAttempt(stage StageDefinition, plan PlanResult, attempt int) (string, error) {
	if attempt == 0 {
		return RenderStagePrompt(stage, PromptOptions{
			Workspace:  plan.Workspace,
			UserPrompt: plan.Prompt,
			MaxSteps:   plan.MaxSteps,
		})
	}
	return RenderRepairPrompt(stage, plan)
}

func validateAcceptedStage(workspace string, stage StageDefinition) error {
	if err := validateGeneratedArtifact(workspace, stage); err != nil {
		return err
	}
	if stage.Name != StageDiagram {
		return nil
	}
	report, err := arcagent.ValidateWorkspaceSources(workspace)
	if err != nil {
		return fmt.Errorf("validating workspace: %w", err)
	}
	if !report.Valid() {
		return fmt.Errorf("validating workspace: %s", report.Error())
	}
	return nil
}

func validateGeneratedArtifact(workspace string, stage StageDefinition) error {
	path := filepath.Join(workspace, stage.ArtifactPath)
	report, err := arcagent.ValidateFile(path)
	if err != nil {
		return fmt.Errorf("validating %s: %w", stage.ArtifactPath, err)
	}
	if !report.Valid() {
		return fmt.Errorf("validating %s: %s", stage.ArtifactPath, report.Error())
	}
	return nil
}

func savePlanManifest(plan PlanResult, manifest arcagent.Manifest) error {
	return SaveManifest(filepath.Join(plan.Workspace, arcagent.ManifestFilename), manifest)
}
