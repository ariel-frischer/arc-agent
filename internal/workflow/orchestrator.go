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
	if err := savePlanManifest(plan, manifest); err != nil {
		return err
	}

	for _, stage := range runnableStages(plan) {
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
			Quiet:    true,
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

func RenderRepairPrompt(stage StageDefinition, plan PlanResult) (string, error) {
	report, _ := arcagent.ValidateFile(filepath.Join(plan.Workspace, stage.ArtifactPath))
	template, err := promptTemplates.ReadFile(filepath.Join("prompts", "repair.md"))
	if err != nil {
		return "", fmt.Errorf("reading repair prompt template: %w", err)
	}
	context, err := priorContext(plan.Workspace, stage.Dependencies)
	if err != nil {
		return "", err
	}
	return renderTemplate(string(template), map[string]string{
		"ArtifactPath":     stage.ArtifactPath,
		"ArtifactContract": stageArtifactContract(stage.ArtifactPath),
		"MaxSteps":         fmt.Sprint(plan.MaxSteps),
		"PriorContext":     context,
		"UserPrompt":       plan.Prompt,
		"ValidationErrors": validationErrors(report),
	}), nil
}

func validateAcceptedStage(workspace string, stage StageDefinition) error {
	if err := validateGeneratedArtifact(workspace, stage); err != nil {
		return err
	}
	if stage.Name != StageDiagram {
		return nil
	}
	report, err := arcagent.ValidateWorkspace(workspace)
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

func validationErrors(report arcagent.ValidationReport) string {
	if len(report.Results) == 0 {
		return "artifact is missing or unreadable"
	}
	if report.Valid() {
		return "artifact passed file validation but failed workflow validation"
	}
	return report.Error()
}

func stageArtifactContract(artifact string) string {
	return fmt.Sprintf("Generate %s using the arc-agent YAML schema for this artifact.", artifact)
}
