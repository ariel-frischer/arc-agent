package workflow

import (
	"os"
	"path/filepath"
	"testing"

	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func TestRenderRepairPromptIncludesFailureContextAndWriteBoundary(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	copyPromptFixture(t, dir, source, arcagent.RequirementsFilename)
	writePromptFile(t, dir, arcagent.EntitiesFilename, "not: valid: yaml:")

	stage, ok := FindStage(StageEntities)
	if !ok {
		t.Fatal("entities stage not found")
	}
	plan := PlanResult{
		Prompt:     "Design a URL shortener like Bitly",
		Workspace:  dir,
		MaxSteps:   7,
		MaxRetries: 1,
	}

	prompt, err := RenderRepairPrompt(stage, plan)
	if err != nil {
		t.Fatalf("rendering repair prompt: %v", err)
	}

	assertContains(t, prompt, "Design a URL shortener like Bitly")
	assertContains(t, prompt, "Stage: entities")
	assertContains(t, prompt, "Write ONLY `02-entities.yaml`")
	assertContains(t, prompt, "Use at most 7 agent steps")
	assertContains(t, prompt, "Expected artifact contract:")
	assertContains(t, prompt, "Generate 02-entities.yaml with schema_version and entities.")
	assertContains(t, prompt, "Include User unless explicitly out of scope.")
	assertContains(t, prompt, "Validation errors to fix:")
	assertContains(t, prompt, "02-entities.yaml: yaml_syntax")
	assertContains(t, prompt, "--- 01-requirements.yaml ---")
	assertContains(t, prompt, "schema_version: \"1.0\"")
}

func TestRenderRepairPromptIncludesSpecificAPIContract(t *testing.T) {
	stage, ok := FindStage(StageAPI)
	if !ok {
		t.Fatal("api stage not found")
	}
	plan := PlanResult{
		Prompt:     "Design a URL shortener like Bitly",
		Workspace:  filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"),
		MaxSteps:   7,
		MaxRetries: 1,
	}

	prompt, err := RenderRepairPrompt(stage, plan)
	if err != nil {
		t.Fatalf("rendering repair prompt: %v", err)
	}

	assertContains(t, prompt, "endpoint_groups items must use name, requirement_ids, and endpoints")
	assertContains(t, prompt, "Do not use api_endpoints")
}

func copyPromptFixture(t *testing.T, dir string, source string, name string) {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(source, name))
	if err != nil {
		t.Fatalf("reading prompt fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		t.Fatalf("writing prompt fixture: %v", err)
	}
}
