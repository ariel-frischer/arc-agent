package workflow

import (
	"path/filepath"
	"testing"
	"time"

	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func TestNewManifestRecordsInitialWorkflowState(t *testing.T) {
	created := time.Date(2026, 5, 14, 20, 0, 0, 0, time.UTC)
	manifest := NewManifest(ManifestOptions{
		Prompt:      "Design chat",
		Slug:        "design-chat",
		Created:     created,
		ToolVersion: "test-version",
		AgentName:   agent.NameCodex,
		Command:     "codex",
		Model:       "test-model",
		MaxSteps:    9,
	})

	if manifest.Prompt != "Design chat" || manifest.Slug != "design-chat" {
		t.Fatalf("unexpected manifest identity: %+v", manifest)
	}
	if !manifest.Created.Equal(created) || manifest.ToolVersion != "test-version" {
		t.Fatalf("unexpected manifest metadata: %+v", manifest)
	}
	if manifest.Agent.Name != string(agent.NameCodex) || manifest.Agent.Command != "codex" || manifest.Agent.Model != "test-model" || manifest.Agent.MaxSteps != 9 {
		t.Fatalf("unexpected agent settings: %+v", manifest.Agent)
	}
	if len(manifest.Stages) != 6 {
		t.Fatalf("stage count = %d", len(manifest.Stages))
	}
	if manifest.Stages[0].Status != StageStatusComplete {
		t.Fatalf("manifest stage should start complete: %+v", manifest.Stages[0])
	}
	if manifest.Stages[1].Status != StageStatusPending {
		t.Fatalf("requirements stage should start pending: %+v", manifest.Stages[1])
	}
}

func TestNewManifestIncludesDeepDivesWhenConfigured(t *testing.T) {
	manifest := NewManifest(ManifestOptions{
		Prompt: "Design chat",
		Slug:   "design-chat",
		Model:  "test-model",
		Stages: WorkflowStages(WorkflowStageOptions{IncludeDeepDives: true}),
	})

	found := false
	for _, stage := range manifest.Stages {
		if stage.Name == string(StageDeepDives) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected deep-dives stage in manifest: %+v", manifest.Stages)
	}
}

func TestManifestStageTransitionsRecordValidation(t *testing.T) {
	manifest := NewManifest(ManifestOptions{
		Prompt: "Design chat",
		Slug:   "design-chat",
		Model:  "test-model",
	})

	if err := SetStageRunning(&manifest, StageRequirements); err != nil {
		t.Fatalf("setting stage running: %v", err)
	}
	if manifest.Stages[1].Status != StageStatusRunning {
		t.Fatalf("status = %q", manifest.Stages[1].Status)
	}

	result := arcagent.ValidationResult{Status: arcagent.ValidationPass}
	if err := SetStageComplete(&manifest, StageRequirements, result); err != nil {
		t.Fatalf("setting stage complete: %v", err)
	}
	if manifest.Stages[1].Status != StageStatusComplete {
		t.Fatalf("status = %q", manifest.Stages[1].Status)
	}
	if manifest.Stages[1].ValidationResult == nil || manifest.Stages[1].ValidationResult.Status != arcagent.ValidationPass {
		t.Fatalf("validation not recorded: %+v", manifest.Stages[1].ValidationResult)
	}

	fail := arcagent.ValidationResult{Status: arcagent.ValidationFail, Artifact: "02-entities.yaml", Rule: "required"}
	if err := SetStageFailed(&manifest, StageEntities, fail); err != nil {
		t.Fatalf("setting stage failed: %v", err)
	}
	if manifest.Stages[2].Status != StageStatusFailed {
		t.Fatalf("status = %q", manifest.Stages[2].Status)
	}
}

func TestSaveLoadManifestDoesNotInferCompletionFromFiles(t *testing.T) {
	dir := t.TempDir()
	manifest := NewManifest(ManifestOptions{
		Prompt: "Design chat",
		Slug:   "design-chat",
		Model:  "test-model",
	})
	if err := SaveManifest(filepath.Join(dir, arcagent.ManifestFilename), manifest); err != nil {
		t.Fatalf("saving manifest: %v", err)
	}
	writePromptFile(t, dir, arcagent.RequirementsFilename, validRequirementsYAML())

	loaded, err := LoadManifest(filepath.Join(dir, arcagent.ManifestFilename))
	if err != nil {
		t.Fatalf("loading manifest: %v", err)
	}
	status, err := StageStatus(loaded, StageRequirements)
	if err != nil {
		t.Fatalf("reading status: %v", err)
	}
	if status != StageStatusPending {
		t.Fatalf("status = %q, want pending despite file presence", status)
	}
}

func validRequirementsYAML() string {
	return `schema_version: "1.0"
problem: Test
functional_requirements:
  - id: FR-001
    description: Create items.
non_functional_requirements:
  - id: NFR-001
    category: latency
    description: Requests are fast.
    measurable_target: p95 under 100 ms.
cap_choice:
  choice: CP
  rationale: Writes need consistency.
latency_targets:
  - operation: create
    target: p95 under 100 ms
throughput: 100 requests per second.
scalability: Scale stateless services horizontally.
durability: Replicate durable storage.
`
}
