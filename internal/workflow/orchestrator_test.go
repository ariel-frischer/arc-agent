package workflow

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func TestOrchestratorRunsStagesSeparatelyAndValidatesWorkspace(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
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
		if call.opts.Model != "test-model" || call.opts.MaxSteps != 4 || call.opts.WorkDir != dir || !call.opts.Quiet {
			t.Fatalf("unexpected run options: %+v", call.opts)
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

	err = Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test"})
	if err == nil {
		t.Fatal("expected invalid stage error")
	}
	if len(fake.calls) != 1 {
		t.Fatalf("agent calls = %d, want 1", len(fake.calls))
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

type fakeAgent struct {
	workspace string
	fixtures  map[string]string
	content   map[string]string
	calls     []fakeAgentCall
}

type fakeAgentCall struct {
	prompt string
	opts   agent.RunOptions
}

func (f *fakeAgent) Run(ctx context.Context, prompt string, opts agent.RunOptions) error {
	f.calls = append(f.calls, fakeAgentCall{prompt: prompt, opts: opts})
	artifact := expectedWriteArtifact(prompt)
	if artifact == "" {
		return nil
	}
	if source := f.fixtures[artifact]; source != "" {
		data, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(f.workspace, artifact), data, 0o600)
	}
	return os.WriteFile(filepath.Join(f.workspace, artifact), []byte(f.content[artifact]), 0o600)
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
