package workflow

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatih/color"
	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func TestOrchestratorRunsStagesSeparatelyAndValidatesWorkspace(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.ManifestFilename)
	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.RequirementsFilename:    filepath.Join(source, arcagent.RequirementsFilename),
			arcagent.EntitiesFilename:        filepath.Join(source, arcagent.EntitiesFilename),
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DeepDivesFilename:       filepath.Join(source, arcagent.DeepDivesFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
	}

	plan, err := Plan(PlanOptions{
		Prompt:     "Design a URL shortener like Bitly",
		Out:        dir,
		Model:      "test-model",
		MaxSteps:   4,
		MaxRetries: 1,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}
	if err := Run(context.Background(), plan, RunOptions{
		Runner:      fake,
		ToolVersion: "0.0.0-test",
	}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	if len(fake.calls) != 6 {
		t.Fatalf("agent calls = %d, want 6", len(fake.calls))
	}
	for _, call := range fake.calls {
		if call.opts.Model != "test-model" || call.opts.MaxSteps != 4 || call.opts.WorkDir != dir || call.opts.Quiet {
			t.Fatalf("unexpected run options: %+v", call.opts)
		}
		if call.opts.ContextScope != agent.ContextScopeWorkspace {
			t.Fatalf("context scope = %q, want workspace", call.opts.ContextScope)
		}
		if call.opts.AccessPolicy.WriteScope != agent.AccessScopeArtifact {
			t.Fatalf("write scope = %q, want artifact", call.opts.AccessPolicy.WriteScope)
		}
		if call.opts.AccessPolicy.Artifact == "" || !strings.Contains(call.prompt, "Write ONLY `"+call.opts.AccessPolicy.Artifact+"`") {
			t.Fatalf("access policy artifact %q does not match prompt %q", call.opts.AccessPolicy.Artifact, call.prompt)
		}
	}

	report, err := arcagent.ValidateWorkspace(dir)
	if err != nil {
		t.Fatalf("validating workspace: %v", err)
	}
	if !report.Valid() {
		t.Fatalf("workspace invalid: %s", report.Error())
	}
	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.MarkdownFilename), "## Understanding the Problem")
	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.MermaidFilename), "flowchart LR")
	assertWorkflowFileMissing(t, filepath.Join(dir, arcagent.ExcalidrawFilename))
	assertWorkflowFileMissing(t, filepath.Join(dir, arcagent.ExcalidrawPNGFilename))
}

func TestPrepareWorkspaceIsolationCopiesArtifactBack(t *testing.T) {
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, arcagent.ManifestFilename), []byte("prompt: test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(workspace, ".arc-agent"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, ".arc-agent", "ignored.log"), []byte("ignore me"), 0o600); err != nil {
		t.Fatal(err)
	}

	opts := agent.RunOptions{
		WorkDir:      workspace,
		ContextScope: agent.ContextScopeWorkspace,
		AccessPolicy: agent.AccessPolicy{
			Workspace: workspace,
			Repo:      filepath.Dir(workspace),
			Artifact:  arcagent.RequirementsFilename,
		},
	}

	isolation, err := prepareWorkspaceIsolation(agent.NameCodex, &opts)
	if err != nil {
		t.Fatalf("preparing isolation: %v", err)
	}
	if isolation == nil {
		t.Fatal("expected isolation")
	}
	defer isolation.cleanup()
	if opts.WorkDir == workspace {
		t.Fatalf("WorkDir was not isolated: %s", opts.WorkDir)
	}
	if opts.AccessPolicy.Workspace != opts.WorkDir || opts.AccessPolicy.Repo != "" {
		t.Fatalf("access policy was not rewritten for isolated workspace: %+v", opts.AccessPolicy)
	}
	if _, err := os.Stat(filepath.Join(opts.WorkDir, arcagent.ManifestFilename)); err != nil {
		t.Fatalf("manifest was not copied into isolated workspace: %v", err)
	}
	if info, err := os.Stat(filepath.Join(opts.WorkDir, "arc-agent")); err != nil {
		t.Fatalf("arc-agent command was not installed into isolated workspace: %v", err)
	} else if info.Mode()&0o111 == 0 {
		t.Fatalf("arc-agent command should be executable, mode = %s", info.Mode())
	}
	if _, err := os.Stat(filepath.Join(opts.WorkDir, ".arc-agent")); !os.IsNotExist(err) {
		t.Fatalf("internal log directory should not be copied, stat err = %v", err)
	}

	want := []byte("schema_version: \"1.0\"\n")
	if err := os.WriteFile(filepath.Join(opts.WorkDir, arcagent.RequirementsFilename), want, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := isolation.finish(); err != nil {
		t.Fatalf("finishing isolation: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(workspace, arcagent.RequirementsFilename))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("copied artifact = %q, want %q", got, want)
	}
}

func TestOrchestratorCanRenderExcalidrawPNGAfterMermaid(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.RequirementsFilename:    filepath.Join(source, arcagent.RequirementsFilename),
			arcagent.EntitiesFilename:        filepath.Join(source, arcagent.EntitiesFilename),
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
	}
	excalirender := fakeWorkflowExcalirender(t)

	plan, err := Plan(PlanOptions{
		Prompt:                 "Design a URL shortener like Bitly",
		Out:                    dir,
		MaxRetries:             0,
		RenderExcalidraw:       true,
		ExcalidrawImageOptions: arcagent.ExcalidrawImageRenderOptions{Command: excalirender, Theme: "dark"},
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	var out bytes.Buffer
	if err := Run(context.Background(), plan, RunOptions{
		Runner:      fake,
		ToolVersion: "0.0.0-test",
		Output:      &out,
	}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.ExcalidrawFilename), `"type": "excalidraw"`)
	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.ExcalidrawPNGFilename), "scale=2")
	assertContains(t, out.String(), "- diagram.excalidraw")
	assertContains(t, out.String(), "- diagram.excalidraw.png")
}

func TestOrchestratorCanDisableAgentOutput(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.RequirementsFilename:    filepath.Join(source, arcagent.RequirementsFilename),
			arcagent.EntitiesFilename:        filepath.Join(source, arcagent.EntitiesFilename),
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
	}

	plan, err := Plan(PlanOptions{
		Prompt:      "Design a URL shortener like Bitly",
		Out:         dir,
		AgentOutput: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}
	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test"}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	for _, call := range fake.calls {
		if !call.opts.Quiet {
			t.Fatalf("agent output disabled should pass quiet run options: %+v", call.opts)
		}
	}
}

func TestOrchestratorDefaultRunnerUsesPlanAgentCommand(t *testing.T) {
	dir := t.TempDir()
	source, err := filepath.Abs(filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"))
	if err != nil {
		t.Fatalf("resolving fixture path: %v", err)
	}
	command := filepath.Join(t.TempDir(), "opencode-wrapper")
	script := fmt.Sprintf(`#!/bin/sh
printf '%%s\n' "$0" > runner-command.txt
cp %s 01-requirements.yaml
cp %s 02-entities.yaml
cp %s 03-api.yaml
cp %s 04-high-level-design.yaml
cp %s 06-diagram.yaml
`, filepath.Join(source, arcagent.RequirementsFilename),
		filepath.Join(source, arcagent.EntitiesFilename),
		filepath.Join(source, arcagent.APIFilename),
		filepath.Join(source, arcagent.HighLevelDesignFilename),
		filepath.Join(source, arcagent.DiagramFilename))
	if err := os.WriteFile(command, []byte(script), 0o755); err != nil {
		t.Fatalf("writing fake command: %v", err)
	}

	plan, err := Plan(PlanOptions{
		Prompt:            "Design a URL shortener like Bitly",
		Out:               dir,
		AgentCommand:      command,
		AgentOutput:       boolPtr(false),
		AgentContextScope: agent.ContextScopeCWD,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}
	if err := Run(context.Background(), plan, RunOptions{ToolVersion: "test"}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	assertWorkflowFileContains(t, filepath.Join(dir, "runner-command.txt"), command)
	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.MarkdownFilename), "## Understanding the Problem")
}

func TestOrchestratorPrintsStageDividersAndColoredStatus(t *testing.T) {
	previousNoColor := color.NoColor
	previousNoColorEnv, hadNoColorEnv := os.LookupEnv("NO_COLOR")
	color.NoColor = false
	if err := os.Unsetenv("NO_COLOR"); err != nil {
		t.Fatalf("unsetting NO_COLOR: %v", err)
	}
	t.Cleanup(func() {
		color.NoColor = previousNoColor
		if hadNoColorEnv {
			_ = os.Setenv("NO_COLOR", previousNoColorEnv)
			return
		}
		_ = os.Unsetenv("NO_COLOR")
	})

	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.RequirementsFilename:    filepath.Join(source, arcagent.RequirementsFilename),
			arcagent.EntitiesFilename:        filepath.Join(source, arcagent.EntitiesFilename),
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
	}
	plan, err := Plan(PlanOptions{
		Prompt: "Design a URL shortener like Bitly",
		Out:    dir,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	var out bytes.Buffer
	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test", Output: &out}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	output := out.String()
	assertContains(t, output, "arc-agent")
	assertContains(t, output, "──────────────")
	assertContains(t, output, "requirements")
	assertContains(t, output, "01-requirements.yaml")
	assertContains(t, output, "\x1b[")
	assertContains(t, output, "RUN")
	assertContains(t, output, "OK")
	assertContains(t, output, "\x1b[36;1mSUMMARY:\x1b[0;22m")
	assertContains(t, output, "\x1b[1mworkspace:\x1b[22m")
	assertContains(t, output, "\x1b[1mfiles:\x1b[22m")
}

func TestOrchestratorPrintsRunSummary(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.EntitiesFilename:        filepath.Join(source, arcagent.EntitiesFilename),
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
		content: map[string]string{
			arcagent.RequirementsFilename: "not: valid: yaml:",
		},
		repairFixtures: map[string]string{
			arcagent.RequirementsFilename: filepath.Join(source, arcagent.RequirementsFilename),
		},
	}
	plan, err := Plan(PlanOptions{
		Prompt:     "Design a URL shortener like Bitly",
		Out:        dir,
		MaxRetries: 1,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	var out bytes.Buffer
	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test", Output: &out}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	output := out.String()
	assertContains(t, output, "SUMMARY:")
	assertContains(t, output, "workspace: "+dir+"\nresume: start (new workspace)")
	assertContains(t, output, "workspace: "+dir)
	assertContains(t, output, "files:")
	assertContains(t, output, "- 01-requirements.yaml")
	assertContains(t, output, "- 06-diagram.yaml")
	assertContains(t, output, "- DESIGN.md")
	assertContains(t, output, "- diagram.mmd")
	assertContains(t, output, "stages_run: 5")
	assertContains(t, output, "retries: 1")
	assertContains(t, output, "errors: 1")
	assertContains(t, output, "elapsed:")
	assertContains(t, output, "- requirements: 1 retry")
}

func TestOrchestratorStopsAfterInvalidStage(t *testing.T) {
	dir := t.TempDir()
	fake := &fakeAgent{
		workspace: dir,
		content: map[string]string{
			arcagent.RequirementsFilename: "not: valid: yaml:",
		},
	}
	plan, err := Plan(PlanOptions{Prompt: "Design chat", Out: dir, MaxRetries: 0})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	var out bytes.Buffer
	err = Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test", Output: &out})
	if err == nil {
		t.Fatal("expected invalid stage error")
	}
	if !strings.Contains(err.Error(), "stage requirements failed (01-requirements.yaml)") {
		t.Fatalf("error %q does not identify failed stage and artifact", err)
	}
	if len(fake.calls) != 1 {
		t.Fatalf("agent calls = %d, want 1", len(fake.calls))
	}
	assertContains(t, out.String(), "elapsed:")

	manifest, loadErr := LoadManifest(filepath.Join(dir, arcagent.ManifestFilename))
	if loadErr != nil {
		t.Fatalf("loading manifest: %v", loadErr)
	}
	status, statusErr := StageStatus(manifest, StageRequirements)
	if statusErr != nil {
		t.Fatalf("reading stage status: %v", statusErr)
	}
	if status != StageStatusFailed {
		t.Fatalf("requirements status = %q", status)
	}
}

func TestOrchestratorRepairsInvalidStageOutput(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.EntitiesFilename:        filepath.Join(source, arcagent.EntitiesFilename),
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
		content: map[string]string{
			arcagent.RequirementsFilename: "not: valid: yaml:",
		},
		repairFixtures: map[string]string{
			arcagent.RequirementsFilename: filepath.Join(source, arcagent.RequirementsFilename),
		},
	}
	plan, err := Plan(PlanOptions{
		Prompt:     "Design a URL shortener like Bitly",
		Out:        dir,
		MaxRetries: 1,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test"}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	if len(fake.calls) != 6 {
		t.Fatalf("agent calls = %d, want 6", len(fake.calls))
	}
	assertContains(t, fake.calls[1].prompt, "Stage: requirements")
	assertContains(t, fake.calls[1].prompt, "Validation errors to fix:")
	assertContains(t, fake.calls[1].prompt, "Write ONLY `01-requirements.yaml`")
}

func TestOrchestratorUsesRepairModelOnlyForRepairAttempts(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.ManifestFilename)
	fake := &fakeAgent{
		workspace: dir,
		content: map[string]string{
			arcagent.RequirementsFilename: "not: valid: yaml:",
		},
		repairFixtures: map[string]string{
			arcagent.RequirementsFilename: filepath.Join(source, arcagent.RequirementsFilename),
		},
	}
	plan, err := Plan(PlanOptions{
		Prompt:      "Design a URL shortener like Bitly",
		Out:         dir,
		Model:       "generation-model",
		RepairModel: "repair-model",
		MaxRetries:  1,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	attempts, validationErrors, err := executeStageWithRepair(context.Background(), plan, fake, mustStage(t, StageRequirements), io.Discard)
	if err != nil {
		t.Fatalf("running stage with repair: %v", err)
	}

	if attempts != 2 || validationErrors != 1 {
		t.Fatalf("attempts/errors = %d/%d, want 2/1", attempts, validationErrors)
	}
	if len(fake.calls) != 2 {
		t.Fatalf("agent calls = %d, want 2", len(fake.calls))
	}
	if fake.calls[0].opts.Model != "generation-model" {
		t.Fatalf("initial attempt model = %q, want generation-model", fake.calls[0].opts.Model)
	}
	if fake.calls[1].opts.Model != "repair-model" {
		t.Fatalf("repair attempt model = %q, want repair-model", fake.calls[1].opts.Model)
	}
}

func TestOrchestratorRetriesRetryableRunError(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.ManifestFilename)
	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.RequirementsFilename: filepath.Join(source, arcagent.RequirementsFilename),
		},
		runErrors: []error{RetryableRunError{Err: fmt.Errorf("direct runner response content was empty")}},
	}
	plan, err := Plan(PlanOptions{
		Prompt:     "Design a URL shortener like Bitly",
		Out:        dir,
		MaxRetries: 1,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	attempts, validationErrors, err := executeStageWithRepair(context.Background(), plan, fake, mustStage(t, StageRequirements), io.Discard)
	if err != nil {
		t.Fatalf("running stage with retryable error: %v", err)
	}

	if attempts != 2 || validationErrors != 1 {
		t.Fatalf("attempts/errors = %d/%d, want 2/1", attempts, validationErrors)
	}
	if len(fake.calls) != 2 {
		t.Fatalf("agent calls = %d, want 2", len(fake.calls))
	}
}

func TestOrchestratorPrintsAttemptAndRetryVisibility(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.ManifestFilename)
	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.RequirementsFilename: filepath.Join(source, arcagent.RequirementsFilename),
		},
		runErrors: []error{RetryableRunError{Err: fmt.Errorf("direct runner response content was empty")}},
	}
	plan, err := Plan(PlanOptions{
		Prompt:     "Design a URL shortener like Bitly",
		Out:        dir,
		MaxRetries: 1,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	var out bytes.Buffer
	_, _, err = executeStageWithRepair(context.Background(), plan, fake, mustStage(t, StageRequirements), &out)
	if err != nil {
		t.Fatalf("running stage with retryable error: %v", err)
	}

	output := out.String()
	assertContains(t, output, "TRY requirements attempt 1/2")
	assertContains(t, output, "RETRY requirements attempt 2/2 after:")
	assertContains(t, output, "TRY requirements attempt 2/2")
}

func TestOrchestratorStopsAfterExhaustedRepair(t *testing.T) {
	dir := t.TempDir()
	fake := &fakeAgent{
		workspace: dir,
		content: map[string]string{
			arcagent.RequirementsFilename: "not: valid: yaml:",
		},
	}
	plan, err := Plan(PlanOptions{Prompt: "Design chat", Out: dir, MaxRetries: 1})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	err = Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test"})
	if err == nil {
		t.Fatal("expected exhausted repair error")
	}
	if len(fake.calls) != 2 {
		t.Fatalf("agent calls = %d, want 2", len(fake.calls))
	}

	manifest, loadErr := LoadManifest(filepath.Join(dir, arcagent.ManifestFilename))
	if loadErr != nil {
		t.Fatalf("loading manifest: %v", loadErr)
	}
	status, statusErr := StageStatus(manifest, StageRequirements)
	if statusErr != nil {
		t.Fatalf("reading stage status: %v", statusErr)
	}
	if status != StageStatusFailed {
		t.Fatalf("requirements status = %q", status)
	}
}

func TestOrchestratorResumeFromStagePreservesEarlierValidatedArtifacts(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.RequirementsFilename)
	copyPromptFixture(t, dir, source, arcagent.EntitiesFilename)

	manifest := NewManifest(ManifestOptions{
		Prompt:      "Design a URL shortener like Bitly",
		Slug:        "design-a-url-shortener-like-bitly",
		ToolVersion: "test",
	})
	for _, stage := range []StageName{StageRequirements, StageEntities} {
		if err := SetStageComplete(&manifest, stage, arcagent.ValidationResult{Status: arcagent.ValidationPass}); err != nil {
			t.Fatalf("marking %s complete: %v", stage, err)
		}
	}
	if err := SaveManifest(filepath.Join(dir, arcagent.ManifestFilename), manifest); err != nil {
		t.Fatalf("saving manifest: %v", err)
	}

	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DeepDivesFilename:       filepath.Join(source, arcagent.DeepDivesFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
	}
	plan, err := Plan(PlanOptions{
		Prompt:    "Design a URL shortener like Bitly",
		Out:       dir,
		FromStage: string(StageAPI),
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test"}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	if len(fake.calls) != 3 {
		t.Fatalf("agent calls = %d, want 3", len(fake.calls))
	}
	assertContains(t, fake.calls[0].prompt, "Write ONLY `03-api.yaml`")
	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.RequirementsFilename), "FR-001")

	resumed, err := LoadManifest(filepath.Join(dir, arcagent.ManifestFilename))
	if err != nil {
		t.Fatalf("loading resumed manifest: %v", err)
	}
	for _, stage := range []StageName{StageRequirements, StageEntities, StageAPI} {
		status, statusErr := StageStatus(resumed, stage)
		if statusErr != nil {
			t.Fatalf("reading %s status: %v", stage, statusErr)
		}
		if status != StageStatusComplete {
			t.Fatalf("%s status = %q", stage, status)
		}
	}
}

func TestOrchestratorPlainRerunResumesExistingWorkspace(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.RequirementsFilename)
	copyPromptFixture(t, dir, source, arcagent.EntitiesFilename)

	manifest := NewManifest(ManifestOptions{
		Prompt:      "Design a URL shortener like Bitly",
		Slug:        "design-a-url-shortener-like-bitly",
		ToolVersion: "test",
	})
	for _, stage := range []StageName{StageRequirements, StageEntities} {
		if err := SetStageComplete(&manifest, stage, arcagent.ValidationResult{Status: arcagent.ValidationPass}); err != nil {
			t.Fatalf("marking %s complete: %v", stage, err)
		}
	}
	if err := SaveManifest(filepath.Join(dir, arcagent.ManifestFilename), manifest); err != nil {
		t.Fatalf("saving manifest: %v", err)
	}

	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
	}
	plan, err := Plan(PlanOptions{
		Prompt: "Design a URL shortener like Bitly",
		Out:    dir,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	var out bytes.Buffer
	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test", Output: &out}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	if len(fake.calls) != 3 {
		t.Fatalf("agent calls = %d, want 3", len(fake.calls))
	}
	assertContains(t, fake.calls[0].prompt, "Write ONLY `03-api.yaml`")
	assertContains(t, out.String(), "resume: api")
	assertContains(t, out.String(), "pending")
}

func TestOrchestratorPlainRerunUsesExistingDeepDivesManifestShape(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	for _, artifact := range []string{
		arcagent.RequirementsFilename,
		arcagent.EntitiesFilename,
		arcagent.APIFilename,
		arcagent.HighLevelDesignFilename,
	} {
		copyPromptFixture(t, dir, source, artifact)
	}

	manifest := NewManifest(ManifestOptions{
		Prompt:      "Design a URL shortener like Bitly",
		Slug:        "design-a-url-shortener-like-bitly",
		ToolVersion: "test",
		Stages:      WorkflowStages(WorkflowStageOptions{IncludeDeepDives: true}),
	})
	for _, stage := range []StageName{StageRequirements, StageEntities, StageAPI, StageHighLevelDesign} {
		if err := SetStageComplete(&manifest, stage, arcagent.ValidationResult{Status: arcagent.ValidationPass}); err != nil {
			t.Fatalf("marking %s complete: %v", stage, err)
		}
	}
	if err := SaveManifest(filepath.Join(dir, arcagent.ManifestFilename), manifest); err != nil {
		t.Fatalf("saving manifest: %v", err)
	}

	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.DeepDivesFilename: filepath.Join(source, arcagent.DeepDivesFilename),
			arcagent.DiagramFilename:   filepath.Join(source, arcagent.DiagramFilename),
		},
	}
	plan, err := Plan(PlanOptions{Prompt: "Design a URL shortener like Bitly", Out: dir})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	var out bytes.Buffer
	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test", Output: &out}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	if len(fake.calls) != 2 {
		t.Fatalf("agent calls = %d, want 2", len(fake.calls))
	}
	assertContains(t, fake.calls[0].prompt, "Write ONLY `05-deep-dives.yaml`")
	assertContains(t, out.String(), "resume: deep-dives")
}

func TestOrchestratorPlainRerunRestartsAtInvalidCompletedArtifact(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.RequirementsFilename)
	writePromptFile(t, dir, arcagent.EntitiesFilename, "not: valid: yaml:")

	manifest := NewManifest(ManifestOptions{
		Prompt:      "Design a URL shortener like Bitly",
		Slug:        "design-a-url-shortener-like-bitly",
		ToolVersion: "test",
	})
	for _, stage := range []StageName{StageRequirements, StageEntities} {
		if err := SetStageComplete(&manifest, stage, arcagent.ValidationResult{Status: arcagent.ValidationPass}); err != nil {
			t.Fatalf("marking %s complete: %v", stage, err)
		}
	}
	if err := SaveManifest(filepath.Join(dir, arcagent.ManifestFilename), manifest); err != nil {
		t.Fatalf("saving manifest: %v", err)
	}

	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.EntitiesFilename:        filepath.Join(source, arcagent.EntitiesFilename),
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
	}
	plan, err := Plan(PlanOptions{Prompt: "Design a URL shortener like Bitly", Out: dir})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	var out bytes.Buffer
	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test", Output: &out}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	if len(fake.calls) != 4 {
		t.Fatalf("agent calls = %d, want 4", len(fake.calls))
	}
	assertContains(t, fake.calls[0].prompt, "Write ONLY `02-entities.yaml`")
	assertContains(t, out.String(), "invalid completed artifact")
}

func TestOrchestratorRestartIgnoresExistingManifest(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.RequirementsFilename)

	manifest := NewManifest(ManifestOptions{
		Prompt:      "Design a URL shortener like Bitly",
		Slug:        "design-a-url-shortener-like-bitly",
		ToolVersion: "test",
	})
	if err := SetStageComplete(&manifest, StageRequirements, arcagent.ValidationResult{Status: arcagent.ValidationPass}); err != nil {
		t.Fatalf("marking requirements complete: %v", err)
	}
	if err := SaveManifest(filepath.Join(dir, arcagent.ManifestFilename), manifest); err != nil {
		t.Fatalf("saving manifest: %v", err)
	}

	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.RequirementsFilename:    filepath.Join(source, arcagent.RequirementsFilename),
			arcagent.EntitiesFilename:        filepath.Join(source, arcagent.EntitiesFilename),
			arcagent.APIFilename:             filepath.Join(source, arcagent.APIFilename),
			arcagent.HighLevelDesignFilename: filepath.Join(source, arcagent.HighLevelDesignFilename),
			arcagent.DiagramFilename:         filepath.Join(source, arcagent.DiagramFilename),
		},
	}
	plan, err := Plan(PlanOptions{
		Prompt:  "Design a URL shortener like Bitly",
		Out:     dir,
		Restart: true,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	var out bytes.Buffer
	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test", Output: &out}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	if len(fake.calls) != 5 {
		t.Fatalf("agent calls = %d, want 5", len(fake.calls))
	}
	assertContains(t, fake.calls[0].prompt, "Write ONLY `01-requirements.yaml`")
	assertContains(t, out.String(), "restart")
}

func TestPlanRejectsUnknownResumeStageBeforeAgentExecution(t *testing.T) {
	_, err := Plan(PlanOptions{
		Prompt:    "Design chat",
		FromStage: "unknown",
	})
	if err == nil {
		t.Fatal("expected unknown resume stage error")
	}
	if !strings.Contains(err.Error(), "valid stages:") {
		t.Fatalf("error %q does not list valid stages", err)
	}
}

func TestOrchestratorResumeRequiresCompletedPriorManifestState(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.RequirementsFilename)
	copyPromptFixture(t, dir, source, arcagent.EntitiesFilename)

	manifest := NewManifest(ManifestOptions{
		Prompt:      "Design a URL shortener like Bitly",
		Slug:        "design-a-url-shortener-like-bitly",
		ToolVersion: "test",
	})
	if err := SetStageComplete(&manifest, StageRequirements, arcagent.ValidationResult{Status: arcagent.ValidationPass}); err != nil {
		t.Fatalf("marking requirements complete: %v", err)
	}
	if err := SaveManifest(filepath.Join(dir, arcagent.ManifestFilename), manifest); err != nil {
		t.Fatalf("saving manifest: %v", err)
	}

	fake := &fakeAgent{workspace: dir}
	plan, err := Plan(PlanOptions{
		Prompt:    "Design a URL shortener like Bitly",
		Out:       dir,
		FromStage: string(StageAPI),
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	err = Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test"})
	if err == nil {
		t.Fatal("expected incomplete prior stage error")
	}
	if len(fake.calls) != 0 {
		t.Fatalf("agent calls = %d, want 0", len(fake.calls))
	}
	if !strings.Contains(err.Error(), "entities") {
		t.Fatalf("error %q does not identify incomplete prior stage", err)
	}
}

type fakeAgent struct {
	workspace      string
	fixtures       map[string]string
	repairFixtures map[string]string
	content        map[string]string
	runErrors      []error
	calls          []fakeAgentCall
}

type fakeAgentCall struct {
	prompt string
	opts   agent.RunOptions
}

func (f *fakeAgent) Run(ctx context.Context, prompt string, opts agent.RunOptions) error {
	f.calls = append(f.calls, fakeAgentCall{prompt: prompt, opts: opts})
	if len(f.runErrors) > 0 {
		err := f.runErrors[0]
		f.runErrors = f.runErrors[1:]
		return err
	}
	artifact := expectedWriteArtifact(prompt)
	if artifact == "" {
		return nil
	}
	if len(f.calls) > 1 && strings.Contains(prompt, "Validation errors to fix:") {
		if source := f.repairFixtures[artifact]; source != "" {
			return copyFakeAgentFixture(f.workspace, artifact, source)
		}
	}
	if source := f.fixtures[artifact]; source != "" {
		return copyFakeAgentFixture(f.workspace, artifact, source)
	}
	return os.WriteFile(filepath.Join(f.workspace, artifact), []byte(f.content[artifact]), 0o600)
}

func copyFakeAgentFixture(workspace string, artifact string, source string) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(workspace, artifact), data, 0o600)
}

func expectedWriteArtifact(prompt string) string {
	for _, artifact := range []string{
		arcagent.RequirementsFilename,
		arcagent.EntitiesFilename,
		arcagent.APIFilename,
		arcagent.HighLevelDesignFilename,
		arcagent.DeepDivesFilename,
		arcagent.DiagramFilename,
	} {
		if strings.Contains(prompt, "Write ONLY `"+artifact+"`") {
			return artifact
		}
	}
	return ""
}

func assertWorkflowFileContains(t *testing.T, path string, want string) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading workflow output: %v", err)
	}
	if !strings.Contains(string(data), want) {
		t.Fatalf("%s missing %q:\n%s", path, want, data)
	}
}

func assertWorkflowFileMissing(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("%s exists or stat failed: %v", path, err)
	}
}

func fakeWorkflowExcalirender(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "excalirender")
	script := `#!/bin/sh
out=""
scale=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o)
      out="$2"
      shift 2
      ;;
    -s)
      scale="$2"
      shift 2
      ;;
    *)
      shift
      ;;
  esac
done
printf 'scale=%s\n' "$scale" > "$out"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("writing fake excalirender: %v", err)
	}
	return path
}

func boolPtr(value bool) *bool {
	return &value
}
