package workflow

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func TestOrchestratorWritesRunLogForEachStageAttempt(t *testing.T) {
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

	if err := Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test"}); err != nil {
		t.Fatalf("running workflow: %v", err)
	}

	if fake.calls[0].opts.LogPath == "" {
		t.Fatal("expected log path in agent run options")
	}
	assertWorkflowFileContains(t, fake.calls[0].opts.LogPath, "Write ONLY `01-requirements.yaml`")
	assertWorkflowFileContains(t, fake.calls[0].opts.LogPath, "agent output:")
	assertWorkflowFileContains(t, fake.calls[0].opts.LogPath, "started_at:")
	assertWorkflowFileContains(t, fake.calls[0].opts.LogPath, "run result:")
	assertWorkflowFileContains(t, fake.calls[0].opts.LogPath, "elapsed:")
	assertWorkflowFileContains(t, fake.calls[0].opts.LogPath, "status: ok")
}

func TestOrchestratorRepairsAPIWorkspaceReferenceFailuresAtAPIStage(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	fake := &fakeAgent{
		workspace: dir,
		fixtures: map[string]string{
			arcagent.RequirementsFilename: filepath.Join(source, arcagent.RequirementsFilename),
			arcagent.EntitiesFilename:     filepath.Join(source, arcagent.EntitiesFilename),
		},
		content: map[string]string{
			arcagent.APIFilename: `schema_version: "1.0"
interface_style: REST
endpoint_groups:
  - name: Search
    requirement_ids:
      - FR-001
    endpoints:
      - method: GET
        path: /v1/search
        description: Search catalog.
        response: SearchResultsPage
        status_codes:
          - 200
`,
		},
		repairFixtures: map[string]string{
			arcagent.APIFilename: filepath.Join(source, arcagent.APIFilename),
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

	err = Run(context.Background(), plan, RunOptions{Runner: fake, ToolVersion: "test"})
	if err == nil {
		t.Fatal("expected later stage failure after API repair")
	}
	if len(fake.calls) < 4 {
		t.Fatalf("agent calls = %d, want at least 4", len(fake.calls))
	}
	assertContains(t, fake.calls[3].prompt, "Validation errors to fix:")
	assertContains(t, fake.calls[3].prompt, "SearchResultsPage")
	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.APIFilename), "ShortURL")

	if _, statErr := os.Stat(stageRunLogPath(dir, StageAPI, 1)); statErr != nil {
		t.Fatalf("expected repair attempt log: %v", statErr)
	}
}
