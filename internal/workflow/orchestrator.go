package workflow

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ariel-frischer/arc-agent/internal/agent"
	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
	"github.com/fatih/color"
)

type AgentRunner interface {
	Run(ctx context.Context, prompt string, opts agent.RunOptions) error
}

type RetryableRunError struct {
	Err error
}

func (e RetryableRunError) Error() string {
	return e.Err.Error()
}

func (e RetryableRunError) Unwrap() error {
	return e.Err
}

type CLIRunner struct {
	Provider agent.Provider
	Command  string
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

type runSummary struct {
	workspace string
	files     []string
	stages    []stageRunResult
	elapsed   time.Duration
}

type stageRunResult struct {
	name    StageName
	retries int
	errors  int
}

func (r CLIRunner) Run(ctx context.Context, prompt string, opts agent.RunOptions) error {
	provider := r.Provider
	if provider == nil {
		var err error
		provider, err = agent.Get(agent.DefaultName)
		if err != nil {
			return err
		}
	}
	if r.Command != "" && opts.Command == "" {
		opts.Command = r.Command
	}
	isolation, err := prepareWorkspaceIsolation(provider.Name(), &opts)
	if err != nil {
		return err
	}
	if isolation != nil {
		defer isolation.cleanup()
	}
	cmd, err := provider.BuildCommand(ctx, prompt, opts)
	if err != nil {
		return err
	}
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
			stdout := io.Writer(os.Stdout)
			if provider.Name() == agent.NameCodex && opts.CodexOutput.CompactEnabled() {
				stdout = agent.NewCodexFormatterWriterWithOptions(agent.CodexFormatterOptions{
					MaxLines:     opts.CodexOutput.LineLimit(),
					ColorEnabled: opts.CodexOutput.ColorEnabled(),
					Writer:       os.Stdout,
				})
				defer flushCodexFormatter(stdout)
			}
			if provider.Name() == agent.NameClaude && !opts.CleanOutput.RawEnabled() {
				stdout = agent.NewClaudeFormatterWriter(opts.CleanOutput, os.Stdout)
				defer flushClaudeFormatter(stdout)
			}
			cmd.Stdout = io.MultiWriter(stdout, logFile)
			cmd.Stderr = io.MultiWriter(os.Stderr, logFile)
		}
	}
	runErr := cmd.Run()
	if isolation != nil && runErr == nil {
		if err := isolation.finish(); err != nil {
			return err
		}
	}
	return runErr
}

func flushCodexFormatter(w io.Writer) {
	if formatter, ok := w.(*agent.CodexFormatterWriter); ok {
		formatter.Flush()
	}
}

func flushClaudeFormatter(w io.Writer) {
	if formatter, ok := w.(*agent.ClaudeFormatterWriter); ok {
		formatter.Flush()
	}
}

type workspaceIsolation struct {
	sourceWorkspace string
	runWorkspace    string
	artifact        string
	cleanup         func()
}

func prepareWorkspaceIsolation(providerName agent.Name, opts *agent.RunOptions) (*workspaceIsolation, error) {
	if !slices.Contains(agent.SupportedNames(), providerName) || agent.EffectiveContextScope(opts.ContextScope) != agent.ContextScopeWorkspace || opts.WorkDir == "" {
		return nil, nil
	}

	sourceWorkspace, err := filepath.Abs(opts.WorkDir)
	if err != nil {
		return nil, fmt.Errorf("resolving agent source workspace: %w", err)
	}
	tempParent, err := os.MkdirTemp("", "arc-agent-workspace-*")
	if err != nil {
		return nil, fmt.Errorf("creating isolated agent workspace: %w", err)
	}
	isolation := &workspaceIsolation{
		sourceWorkspace: sourceWorkspace,
		runWorkspace:    filepath.Join(tempParent, filepath.Base(sourceWorkspace)),
		artifact:        opts.AccessPolicy.Artifact,
		cleanup: func() {
			_ = os.RemoveAll(tempParent)
		},
	}
	if err := copyWorkspaceRootFiles(sourceWorkspace, isolation.runWorkspace); err != nil {
		isolation.cleanup()
		return nil, err
	}
	if err := installWorkspaceArcAgentCommand(isolation.runWorkspace); err != nil {
		isolation.cleanup()
		return nil, err
	}

	opts.WorkDir = isolation.runWorkspace
	policy := opts.AccessPolicy
	policy.Workspace = isolation.runWorkspace
	policy.Repo = ""
	opts.AccessPolicy = policy
	return isolation, nil
}

func (i *workspaceIsolation) finish() error {
	if i.artifact == "" {
		return nil
	}
	source := filepath.Join(i.runWorkspace, i.artifact)
	if _, err := os.Stat(source); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat isolated artifact %s: %w", source, err)
	}
	if err := copyFile(source, filepath.Join(i.sourceWorkspace, i.artifact)); err != nil {
		return fmt.Errorf("copying isolated artifact %s back to workspace: %w", i.artifact, err)
	}
	return nil
}

func copyWorkspaceRootFiles(sourceWorkspace string, runWorkspace string) error {
	entries, err := os.ReadDir(sourceWorkspace)
	if err != nil {
		return fmt.Errorf("reading workspace %s: %w", sourceWorkspace, err)
	}
	if err := os.MkdirAll(runWorkspace, 0o755); err != nil {
		return fmt.Errorf("creating isolated workspace %s: %w", runWorkspace, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeType != 0 {
			continue
		}
		name := entry.Name()
		if err := copyFile(filepath.Join(sourceWorkspace, name), filepath.Join(runWorkspace, name)); err != nil {
			return err
		}
	}
	return nil
}

func installWorkspaceArcAgentCommand(workspace string) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolving current executable for isolated workspace: %w", err)
	}
	destination := filepath.Join(workspace, "arc-agent")
	if err := copyFile(executable, destination); err != nil {
		return fmt.Errorf("installing isolated arc-agent command: %w", err)
	}
	if err := os.Chmod(destination, 0o755); err != nil {
		return fmt.Errorf("marking isolated arc-agent command executable: %w", err)
	}
	return nil
}

func copyFile(source string, destination string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("reading %s: %w", source, err)
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return fmt.Errorf("creating parent for %s: %w", destination, err)
	}
	if err := os.WriteFile(destination, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", destination, err)
	}
	return nil
}

func Run(ctx context.Context, plan PlanResult, opts RunOptions) (err error) {
	started := time.Now()
	out := outputWriter(opts.Output)
	defer func() {
		if err != nil {
			_ = printElapsed(out, time.Since(started))
		}
	}()

	runner := opts.Runner
	if runner == nil {
		provider, err := agent.Get(plan.AgentName)
		if err != nil {
			return err
		}
		runner = CLIRunner{Provider: provider, Command: plan.AgentCommand}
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
	if _, err := fmt.Fprintf(out, "workspace: %s\n", plan.Workspace); err != nil {
		return err
	}
	if err := printResumeDecision(out, decision); err != nil {
		return err
	}

	summary := runSummary{
		workspace: plan.Workspace,
		files:     []string{arcagent.ManifestFilename},
	}
	for _, stage := range runnableStages(plan, decision) {
		if plan.AgentOutput {
			if err := printStageStart(out, stage); err != nil {
				return err
			}
		}
		result, err := runStage(ctx, plan, runner, stage, &manifest, out)
		if err != nil {
			err = fmt.Errorf("stage %s failed (%s): %w", stage.Name, stage.ArtifactPath, err)
			if plan.AgentOutput {
				_ = printStageFailed(out, stage, err)
			}
			return err
		}
		summary.stages = append(summary.stages, result)
		summary.files = append(summary.files, stage.ArtifactPath)
		if plan.AgentOutput {
			if err := printStageComplete(out, stage); err != nil {
				return err
			}
		}
	}
	rendered, err := renderCompletedWorkspace(plan)
	if err != nil {
		return err
	}
	summary.files = append(summary.files, rendered...)
	summary.elapsed = time.Since(started)
	return printRunSummary(out, summary)
}

func renderCompletedWorkspace(plan PlanResult) ([]string, error) {
	if err := arcagent.RenderMarkdown(plan.Workspace); err != nil {
		return nil, fmt.Errorf("rendering markdown: %w", err)
	}
	if err := arcagent.RenderMermaid(plan.Workspace); err != nil {
		return nil, fmt.Errorf("rendering mermaid: %w", err)
	}
	rendered := []string{arcagent.MarkdownFilename, arcagent.MermaidFilename}
	if !plan.RenderExcalidraw {
		return rendered, nil
	}
	if err := arcagent.RenderExcalidrawPNG(plan.Workspace, plan.ExcalidrawImageOptions); err != nil {
		return nil, fmt.Errorf("rendering excalidraw png: %w", err)
	}
	rendered = append(rendered, arcagent.ExcalidrawFilename, arcagent.ExcalidrawPNGFilename)
	return rendered, nil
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
		AgentName:   plan.AgentName,
		Command:     plan.AgentCommand,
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
	if _, err := fmt.Fprintln(w, workflowDivider("arc-agent", 40)); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "%s %s -> %s\n", workflowStatus(color.FgCyan, "RUN"), stage.Name, stage.ArtifactPath)
	return err
}

func printStageAttempt(w io.Writer, stage StageDefinition, attempt int, maxAttempts int, model string) error {
	_, err := fmt.Fprintf(w, "%s %s attempt %d/%d (model: %s)\n", workflowStatus(color.FgCyan, "TRY"), stage.Name, attempt+1, maxAttempts, model)
	return err
}

func printStageRetry(w io.Writer, stage StageDefinition, nextAttempt int, maxAttempts int, reason error) error {
	_, err := fmt.Fprintf(w, "%s %s attempt %d/%d after: %v\n", workflowStatus(color.FgYellow, "RETRY"), stage.Name, nextAttempt+1, maxAttempts, reason)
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

func printRunSummary(w io.Writer, summary runSummary) error {
	if _, err := fmt.Fprintln(w, workflowStatus(color.FgCyan, "SUMMARY:")); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s %s\n", workflowLabel("workspace:"), summary.workspace); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, workflowLabel("files:")); err != nil {
		return err
	}
	for _, file := range uniqueStrings(summary.files) {
		if _, err := fmt.Fprintf(w, "- %s\n", file); err != nil {
			return err
		}
	}

	stagesRun, retries, errors := summarizeStageRuns(summary.stages)
	if _, err := fmt.Fprintf(w, "%s %d\n", workflowLabel("stages_run:"), stagesRun); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s %d\n", workflowLabel("retries:"), retries); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s %d\n", workflowLabel("errors:"), errors); err != nil {
		return err
	}
	if err := printElapsed(w, summary.elapsed); err != nil {
		return err
	}
	for _, stage := range summary.stages {
		if stage.retries == 0 && stage.errors == 0 {
			continue
		}
		if _, err := fmt.Fprintf(w, "- %s: %s", stage.name, pluralize(stage.retries, "retry")); err != nil {
			return err
		}
		if stage.errors > 0 {
			if _, err := fmt.Fprintf(w, ", %s", pluralize(stage.errors, "error")); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	return nil
}

func printElapsed(w io.Writer, elapsed time.Duration) error {
	_, err := fmt.Fprintf(w, "%s %s\n", workflowLabel("elapsed:"), elapsed.Round(time.Millisecond))
	return err
}

func summarizeStageRuns(stages []stageRunResult) (int, int, int) {
	retries := 0
	errors := 0
	for _, stage := range stages {
		retries += stage.retries
		errors += stage.errors
	}
	return len(stages), retries, errors
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	unique := make([]string, 0, len(values))
	for _, value := range values {
		if seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
	}
	return unique
}

func pluralize(count int, singular string) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, singular)
	}
	return fmt.Sprintf("%d %ss", count, singular)
}

func workflowStatus(attribute color.Attribute, label string) string {
	return color.New(attribute, color.Bold).Sprint(label)
}

func workflowLabel(label string) string {
	return color.New(color.Bold).Sprint(label)
}

func workflowDivider(label string, width int) string {
	if width <= len(label)+2 {
		return color.New(color.FgCyan, color.Bold).Sprint(label)
	}
	ruleWidth := width - len(label) - 2
	leftWidth := (ruleWidth + 1) / 2
	rightWidth := ruleWidth / 2
	rule := color.New(color.Faint)
	marker := color.New(color.FgCyan, color.Bold)
	return rule.Sprint(strings.Repeat("─", leftWidth)+" ") +
		marker.Sprint(label) +
		rule.Sprint(" "+strings.Repeat("─", rightWidth))
}

func runStage(
	ctx context.Context,
	plan PlanResult,
	runner AgentRunner,
	stage StageDefinition,
	manifest *arcagent.Manifest,
	out io.Writer,
) (stageRunResult, error) {
	result := stageRunResult{name: stage.Name}
	if err := SetStageRunning(manifest, stage.Name); err != nil {
		return result, err
	}
	if err := savePlanManifest(plan, *manifest); err != nil {
		return result, err
	}

	attempts, validationErrors, err := executeStageWithRepair(ctx, plan, runner, stage, out)
	result.retries = retryCount(attempts)
	result.errors = validationErrors
	if err != nil {
		result := arcagent.ValidationResult{
			Status:   arcagent.ValidationFail,
			Artifact: stage.ArtifactPath,
			Rule:     "stage_execution",
			Message:  err.Error(),
		}
		_ = SetStageFailed(manifest, stage.Name, result)
		_ = savePlanManifest(plan, *manifest)
		return stageRunResult{name: stage.Name, retries: retryCount(attempts), errors: validationErrors}, err
	}

	validationResult := arcagent.ValidationResult{Status: arcagent.ValidationPass, Artifact: stage.ArtifactPath}
	if err := SetStageComplete(manifest, stage.Name, validationResult); err != nil {
		return result, err
	}
	if err := savePlanManifest(plan, *manifest); err != nil {
		return result, err
	}
	return result, validateAcceptedStage(plan.Workspace, stage)
}

func executeStageWithRepair(
	ctx context.Context,
	plan PlanResult,
	runner AgentRunner,
	stage StageDefinition,
	out io.Writer,
) (int, int, error) {
	attempts := 0
	validationErrors := 0
	maxAttempts := plan.MaxRetries + 1
	for attempt := 0; attempt <= plan.MaxRetries; attempt++ {
		attempts++
		prompt, err := stagePromptForAttempt(stage, plan, attempt)
		if err != nil {
			return attempts, validationErrors, err
		}
		logPath, err := initializeStageRunLog(plan, stage, attempt, prompt)
		if err != nil {
			return attempts, validationErrors, err
		}
		if plan.AgentOutput {
			if err := printStageAttempt(out, stage, attempt, maxAttempts, modelForAttempt(plan, attempt)); err != nil {
				return attempts, validationErrors, err
			}
		}
		started := time.Now()
		if err := runner.Run(ctx, prompt, agent.RunOptions{
			Model:        modelForAttempt(plan, attempt),
			WorkDir:      plan.Workspace,
			Quiet:        !plan.AgentOutput,
			MaxSteps:     plan.MaxSteps,
			LogPath:      logPath,
			ContextScope: plan.AgentContextScope,
			AccessPolicy: plan.AccessPolicy.WithArtifact(stage.ArtifactPath),
			CodexOutput:  plan.CodexOutput,
			CleanOutput:  plan.CleanOutput,
		}); err != nil {
			elapsed := time.Since(started)
			retryable := isRetryableRunError(err) && attempt < plan.MaxRetries
			_ = appendStageRunLog(logPath, stageRunLogEntry{
				Elapsed:   elapsed,
				Error:     err,
				Retryable: retryable,
				Next:      retryable,
			})
			if isRetryableRunError(err) && attempt < plan.MaxRetries {
				validationErrors++
				if plan.AgentOutput {
					if err := printStageRetry(out, stage, attempt+1, maxAttempts, err); err != nil {
						return attempts, validationErrors, err
					}
				}
				continue
			}
			return attempts, validationErrors, fmt.Errorf("running %s stage: %w", stage.Name, err)
		}
		if err := validateGeneratedArtifact(plan.Workspace, stage); err == nil {
			_ = appendStageRunLog(logPath, stageRunLogEntry{Elapsed: time.Since(started)})
			return attempts, validationErrors, nil
		} else if attempt == plan.MaxRetries {
			validationErrors++
			_ = appendStageRunLog(logPath, stageRunLogEntry{Elapsed: time.Since(started), Error: err})
			return attempts, validationErrors, err
		} else {
			validationErrors++
			_ = appendStageRunLog(logPath, stageRunLogEntry{Elapsed: time.Since(started), Error: err, Retryable: true, Next: true})
			if plan.AgentOutput {
				if err := printStageRetry(out, stage, attempt+1, maxAttempts, err); err != nil {
					return attempts, validationErrors, err
				}
			}
		}
	}
	return attempts, validationErrors, nil
}

func isRetryableRunError(err error) bool {
	var retryable RetryableRunError
	return errors.As(err, &retryable)
}

func retryCount(attempts int) int {
	if attempts == 0 {
		return 0
	}
	return attempts - 1
}

func initializeStageRunLog(plan PlanResult, stage StageDefinition, attempt int, prompt string) (string, error) {
	logPath := stageRunLogPath(plan.Workspace, stage.Name, attempt)
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return "", fmt.Errorf("creating run log directory: %w", err)
	}
	content := fmt.Sprintf("stage: %s\nartifact: %s\nattempt: %d\nmax_attempts: %d\nmodel: %s\nstarted_at: %s\n\nprompt:\n%s\n\nagent output:\n", stage.Name, stage.ArtifactPath, attempt+1, plan.MaxRetries+1, modelForAttempt(plan, attempt), time.Now().Format(time.RFC3339Nano), prompt)
	if err := os.WriteFile(logPath, []byte(content), 0o600); err != nil {
		return "", fmt.Errorf("writing run log %s: %w", logPath, err)
	}
	return logPath, nil
}

type stageRunLogEntry struct {
	Elapsed   time.Duration
	Error     error
	Retryable bool
	Next      bool
}

func appendStageRunLog(path string, entry stageRunLogEntry) error {
	if path == "" {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n\nrun result:\nfinished_at: %s\nelapsed: %s\n", time.Now().Format(time.RFC3339Nano), entry.Elapsed.Round(time.Millisecond))
	if entry.Error == nil {
		b.WriteString("status: ok\n")
	} else {
		b.WriteString("status: error\n")
		fmt.Fprintf(&b, "retryable: %t\nretry_scheduled: %t\nerror: %s\n", entry.Retryable, entry.Next, entry.Error)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()
	_, err = f.WriteString(b.String())
	return err
}

func modelForAttempt(plan PlanResult, attempt int) string {
	if attempt == 0 {
		return plan.Model
	}
	return plan.RepairModel
}

func stageRunLogPath(workspace string, stage StageName, attempt int) string {
	return filepath.Join(workspace, ".arc-agent", "logs", fmt.Sprintf("%s-attempt-%d.log", stage, attempt+1))
}

func stagePromptForAttempt(stage StageDefinition, plan PlanResult, attempt int) (string, error) {
	if attempt == 0 {
		return RenderStagePrompt(stage, PromptOptions{
			Workspace:   plan.Workspace,
			UserPrompt:  plan.Prompt,
			MaxSteps:    plan.MaxSteps,
			CanValidate: plan.AccessPolicy.CanRunValidation(),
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
