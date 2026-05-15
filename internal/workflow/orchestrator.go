package workflow

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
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
	Output      io.Writer
}

type resumeDecision struct {
	startStage StageName
	reason     string
	runAll     bool
}

func (r OpenCodeRunner) Run(ctx context.Context, prompt string, opts agent.RunOptions) error {
	runner := r.OpenCode
	if runner.Command == "" {
		runner = agent.NewOpenCode()
	}
	cmd := runner.BuildCommand(ctx, prompt, opts)
	if opts.LogPath != "" {
		logFile, err := os.OpenFile(opts.LogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return fmt.Errorf("opening run log %s: %w", opts.LogPath, err)
		}
		defer func() {
			_ = logFile.Close()
		}()

		if opts.Quiet {
			cmd.Stdout = logFile
			cmd.Stderr = logFile
		} else {
			cmd.Stdout = io.MultiWriter(os.Stdout, logFile)
			cmd.Stderr = io.MultiWriter(os.Stderr, logFile)
		}
	}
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
	plan = alignPlanWithExistingManifest(plan)

	manifest, decision, err := initializeOrLoadManifest(plan, opts.ToolVersion)
	if err != nil {
		return err
	}
	if err := validateResumePrerequisites(plan, manifest); err != nil {
		return err
	}
	if err := savePlanManifest(plan, manifest); err != nil {
		return err
	}
	if err := printResumeDecision(outputWriter(opts.Output), decision); err != nil {
		return err
	}

	out := outputWriter(opts.Output)
	for _, stage := range runnableStages(plan, decision) {
		if plan.AgentOutput {
			if err := printStageStart(out, stage); err != nil {
				return err
			}
		}
		if err := runStage(ctx, plan, runner, stage, &manifest); err != nil {
			err = fmt.Errorf("stage %s failed (%s): %w", stage.Name, stage.ArtifactPath, err)
			if plan.AgentOutput {
				_ = printStageFailed(out, stage, err)
			}
			return err
		}
		if plan.AgentOutput {
			if err := printStageComplete(out, stage); err != nil {
				return err
			}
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

func alignPlanWithExistingManifest(plan PlanResult) PlanResult {
	if plan.Restart {
		return plan
	}
	manifest, err := LoadManifest(filepath.Join(plan.Workspace, arcagent.ManifestFilename))
	if err != nil {
		return plan
	}
	includeDeepDives := manifestIncludesStage(manifest, StageDeepDives)
	plan.IncludeDeepDives = includeDeepDives
	plan.Stages = WorkflowStages(WorkflowStageOptions{IncludeDeepDives: includeDeepDives})
	return plan
}

func manifestIncludesStage(manifest arcagent.Manifest, name StageName) bool {
	for _, stage := range manifest.Stages {
		if stage.Name == string(name) {
			return true
		}
	}
	return false
}

func initializeOrLoadManifest(plan PlanResult, toolVersion string) (arcagent.Manifest, resumeDecision, error) {
	path := filepath.Join(plan.Workspace, arcagent.ManifestFilename)
	if plan.FromStage != "" {
		manifest, err := LoadManifest(path)
		if err != nil {
			return arcagent.Manifest{}, resumeDecision{}, fmt.Errorf("loading resume manifest: %w", err)
		}
		return manifest, resumeDecision{startStage: plan.FromStage, reason: "explicit --from-stage"}, nil
	}
	if plan.Restart {
		return newPlanManifest(plan, toolVersion), resumeDecision{runAll: true, reason: "restart requested"}, nil
	}
	if _, err := os.Stat(path); err == nil {
		manifest, err := LoadManifest(path)
		if err != nil {
			return arcagent.Manifest{}, resumeDecision{}, fmt.Errorf("loading existing manifest: %w", err)
		}
		decision, err := inferResumeDecision(plan, manifest)
		if err != nil {
			return arcagent.Manifest{}, resumeDecision{}, err
		}
		return manifest, decision, nil
	} else if !os.IsNotExist(err) {
		return arcagent.Manifest{}, resumeDecision{}, fmt.Errorf("checking manifest %s: %w", path, err)
	}

	return newPlanManifest(plan, toolVersion), resumeDecision{runAll: true, reason: "new workspace"}, nil
}

func newPlanManifest(plan PlanResult, toolVersion string) arcagent.Manifest {
	return NewManifest(ManifestOptions{
		Prompt:      plan.Prompt,
		Slug:        plan.Slug,
		ToolVersion: toolVersion,
		Model:       plan.Model,
		MaxSteps:    plan.MaxSteps,
		Stages:      plan.Stages,
	})
}

func inferResumeDecision(plan PlanResult, manifest arcagent.Manifest) (resumeDecision, error) {
	for _, stage := range plan.Stages {
		if !stage.AgentGenerated {
			continue
		}
		status, err := StageStatus(manifest, stage.Name)
		if err != nil {
			return resumeDecision{startStage: stage.Name, reason: "missing from manifest"}, nil
		}
		if status != StageStatusComplete {
			return resumeDecision{startStage: stage.Name, reason: fmt.Sprintf("%s status", status)}, nil
		}
		if err := validateGeneratedArtifact(plan.Workspace, stage); err != nil {
			return resumeDecision{
				startStage: stage.Name,
				reason:     fmt.Sprintf("invalid completed artifact: %v", err),
			}, nil
		}
	}
	return resumeDecision{reason: "workspace already complete"}, nil
}

func runnableStages(plan PlanResult, decision resumeDecision) []StageDefinition {
	stages := make([]StageDefinition, 0, len(plan.Stages))
	started := decision.runAll
	if decision.startStage == "" && !decision.runAll {
		return stages
	}
	for _, stage := range plan.Stages {
		if stage.Name == StageManifest || stage.Name == StageAssemble {
			continue
		}
		if !started && stage.Name == decision.startStage {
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
	stage, ok := findPlanStage(plan, plan.FromStage)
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

func findPlanStage(plan PlanResult, name StageName) (StageDefinition, bool) {
	for _, stage := range plan.Stages {
		if stage.Name == name {
			return stage, true
		}
	}
	return StageDefinition{}, false
}

func outputWriter(w io.Writer) io.Writer {
	if w != nil {
		return w
	}
	return io.Discard
}

func printResumeDecision(w io.Writer, decision resumeDecision) error {
	if decision.runAll {
		_, err := fmt.Fprintf(w, "resume: start (%s)\n", decision.reason)
		return err
	}
	if decision.startStage == "" {
		_, err := fmt.Fprintf(w, "resume: complete (%s)\n", decision.reason)
		return err
	}
	_, err := fmt.Fprintf(w, "resume: %s (%s)\n", decision.startStage, decision.reason)
	return err
}

func printStageStart(w io.Writer, stage StageDefinition) error {
	if _, err := fmt.Fprintln(w, color.New(color.Faint).Sprint(strings.Repeat("─", 40))); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "%s %s -> %s\n", workflowStatus(color.FgCyan, "RUN"), stage.Name, stage.ArtifactPath)
	return err
}

func printStageComplete(w io.Writer, stage StageDefinition) error {
	_, err := fmt.Fprintf(w, "%s %s\n", workflowStatus(color.FgGreen, "OK"), stage.Name)
	return err
}

func printStageFailed(w io.Writer, stage StageDefinition, stageErr error) error {
	_, err := fmt.Fprintf(w, "%s %s: %v\n", workflowStatus(color.FgRed, "FAIL"), stage.Name, stageErr)
	return err
}

func workflowStatus(attribute color.Attribute, label string) string {
	return color.New(attribute, color.Bold).Sprint(label)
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
		logPath, err := initializeStageRunLog(plan, stage, attempt, prompt)
		if err != nil {
			return err
		}
		if err := runner.Run(ctx, prompt, agent.RunOptions{
			Model:    plan.Model,
			WorkDir:  plan.Workspace,
			Quiet:    !plan.AgentOutput,
			MaxSteps: plan.MaxSteps,
			LogPath:  logPath,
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

func initializeStageRunLog(plan PlanResult, stage StageDefinition, attempt int, prompt string) (string, error) {
	logPath := stageRunLogPath(plan.Workspace, stage.Name, attempt)
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return "", fmt.Errorf("creating run log directory: %w", err)
	}
	content := fmt.Sprintf("stage: %s\nartifact: %s\nattempt: %d\nmodel: %s\n\nprompt:\n%s\n\nagent output:\n", stage.Name, stage.ArtifactPath, attempt+1, plan.Model, prompt)
	if err := os.WriteFile(logPath, []byte(content), 0o600); err != nil {
		return "", fmt.Errorf("writing run log %s: %w", logPath, err)
	}
	return logPath, nil
}

func stageRunLogPath(workspace string, stage StageName, attempt int) string {
	return filepath.Join(workspace, ".arc-agent", "logs", fmt.Sprintf("%s-attempt-%d.log", stage, attempt+1))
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
	report, err := arcagent.ValidateWorkspaceArtifactReferences(workspace, stage.ArtifactPath)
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
