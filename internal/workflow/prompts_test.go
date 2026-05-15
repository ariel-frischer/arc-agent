package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
)

func TestPlanDerivesWorkspaceAndStageOrder(t *testing.T) {
	plan, err := Plan(PlanOptions{
		Prompt:     "Design a URL shortener like Bitly",
		Model:      "test-model",
		MaxSteps:   12,
		MaxRetries: 2,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	if plan.Workspace != filepath.Join("designs", "design-a-url-shortener-like-bitly") {
		t.Fatalf("workspace = %q", plan.Workspace)
	}
	if plan.Model != "test-model" || plan.MaxSteps != 12 || plan.MaxRetries != 2 {
		t.Fatalf("unexpected plan options: %+v", plan)
	}

	names := stageNames(plan.Stages)
	want := []StageName{
		StageManifest,
		StageRequirements,
		StageEntities,
		StageAPI,
		StageHighLevelDesign,
		StageDiagram,
		StageAssemble,
	}
	assertStageNames(t, names, want)
}

func TestPlanIncludesDeepDivesWhenRequested(t *testing.T) {
	plan, err := Plan(PlanOptions{
		Prompt:           "Design a URL shortener like Bitly",
		IncludeDeepDives: true,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	names := stageNames(plan.Stages)
	want := []StageName{
		StageManifest,
		StageRequirements,
		StageEntities,
		StageAPI,
		StageHighLevelDesign,
		StageDeepDives,
		StageDiagram,
		StageAssemble,
	}
	assertStageNames(t, names, want)
}

func assertStageNames(t *testing.T, got []StageName, want []StageName) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("stage count = %d, want %d: %v", len(got), len(want), got)
	}
	for i, name := range want {
		if got[i] != name {
			t.Fatalf("stage %d = %q, want %q", i, got[i], name)
		}
	}
}

func TestPlanRejectsUnknownFromStage(t *testing.T) {
	_, err := Plan(PlanOptions{
		Prompt:    "Design a feed",
		FromStage: "not-a-stage",
	})
	if err == nil {
		t.Fatal("expected invalid from-stage error")
	}
}

func TestRenderStagePromptIncludesContextAndBudget(t *testing.T) {
	dir := t.TempDir()
	writePromptFile(t, dir, "01-requirements.yaml", `schema_version: "1.0"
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
`)

	prompt, err := RenderStagePrompt(StageDefinition{
		Name:            StageEntities,
		ArtifactPath:    "02-entities.yaml",
		Dependencies:    []StageName{StageRequirements},
		DefaultMaxSteps: 50,
		AgentGenerated:  true,
		PromptTemplate:  "entities.md",
	}, PromptOptions{
		Workspace:   dir,
		UserPrompt:  "Design a test system",
		MaxSteps:    6,
		CanValidate: true,
	})
	if err != nil {
		t.Fatalf("rendering prompt: %v", err)
	}

	assertContains(t, prompt, "Design a test system")
	assertContains(t, prompt, "Write ONLY `02-entities.yaml`")
	assertContains(t, prompt, "arc-agent validate 02-entities.yaml")
	assertContains(t, prompt, "Use at most 6 agent steps")
	assertContains(t, prompt, "--- 01-requirements.yaml ---")
	assertContains(t, prompt, "schema_version: \"1.0\"")
	assertContains(t, prompt, "Hello Interview system design rubric:")
	assertContains(t, prompt, "Bad is the naive design")
	assertContains(t, prompt, "URL shortener redirects: Bad = read every redirect from primary storage")
}

func TestRenderStagePromptOmitsValidationCommandWhenBashDenied(t *testing.T) {
	prompt, err := RenderStagePrompt(StageDefinition{
		Name:            StageRequirements,
		ArtifactPath:    "01-requirements.yaml",
		AgentGenerated:  true,
		PromptTemplate:  "requirements.md",
		DefaultMaxSteps: 50,
	}, PromptOptions{
		Workspace:   t.TempDir(),
		UserPrompt:  "Design chat",
		MaxSteps:    6,
		CanValidate: false,
	})
	if err != nil {
		t.Fatalf("rendering prompt: %v", err)
	}

	assertContains(t, prompt, "Do not run shell commands for validation in this permission profile.")
	assertNotContains(t, prompt, "arc-agent validate 01-requirements.yaml")
}

func TestRenderStagePromptIncludesValidationCommandWhenBashAllowed(t *testing.T) {
	prompt, err := RenderStagePrompt(StageDefinition{
		Name:            StageRequirements,
		ArtifactPath:    "01-requirements.yaml",
		AgentGenerated:  true,
		PromptTemplate:  "requirements.md",
		DefaultMaxSteps: 50,
	}, PromptOptions{
		Workspace:   t.TempDir(),
		UserPrompt:  "Design chat",
		MaxSteps:    6,
		CanValidate: true,
	})
	if err != nil {
		t.Fatalf("rendering prompt: %v", err)
	}

	assertContains(t, prompt, "arc-agent validate 01-requirements.yaml")
	assertNotContains(t, prompt, "Do not run shell commands for validation in this permission profile.")
}

func TestRenderRepairPromptIncludesSelfContainedRubricAndEntityContract(t *testing.T) {
	dir := t.TempDir()
	plan, err := Plan(PlanOptions{
		Prompt:    "Design a URL shortener like Bitly",
		Out:       dir,
		MaxSteps:  6,
		FromStage: string(StageEntities),
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}
	stage := StageDefinition{
		Name:         StageEntities,
		ArtifactPath: "02-entities.yaml",
	}

	prompt, err := RenderRepairPrompt(stage, plan)
	if err != nil {
		t.Fatalf("rendering repair prompt: %v", err)
	}

	assertContains(t, prompt, "Hello Interview system design rubric:")
	assertContains(t, prompt, "Reference solution shapes to imitate:")
	assertContains(t, prompt, "Generate 02-entities.yaml with schema_version and entities.")
	assertContains(t, prompt, "Include User unless explicitly out of scope.")
}

func TestRenderDiagramRepairPromptRequiresReadableTextContrast(t *testing.T) {
	dir := t.TempDir()
	plan, err := Plan(PlanOptions{
		Prompt:    "Design a music streaming service",
		Out:       dir,
		MaxSteps:  6,
		FromStage: string(StageDiagram),
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}
	stage := StageDefinition{
		Name:         StageDiagram,
		ArtifactPath: "06-diagram.yaml",
	}

	prompt, err := RenderRepairPrompt(stage, plan)
	if err != nil {
		t.Fatalf("rendering repair prompt: %v", err)
	}

	assertContains(t, prompt, "Every filled classDef or style must set an explicit high-contrast color")
	assertContains(t, prompt, "Use dark text on light fills or white text on dark fills")
}

func TestRenderDiagramPromptRequiresMermaidValidation(t *testing.T) {
	prompt, err := RenderStagePrompt(mustStage(t, StageDiagram), PromptOptions{
		Workspace:   filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"),
		UserPrompt:  "Design a URL shortener like Bitly",
		MaxSteps:    50,
		CanValidate: true,
	})
	if err != nil {
		t.Fatalf("rendering diagram prompt: %v", err)
	}

	assertContains(t, prompt, "mmdc -q -i")
	assertContains(t, prompt, "arc-agent validate 06-diagram.yaml")
	assertContains(t, prompt, "Fix all Mermaid parse errors")
	assertContains(t, prompt, "Use exactly these top-level keys: `schema_version`, `title`, `intent`")
	assertContains(t, prompt, "`title` is required")
	assertContains(t, prompt, "`description` is required")
	assertContains(t, prompt, "`intent` is required")
	assertContains(t, prompt, "Do not add a")
	assertContains(t, prompt, "second detailed diagram")
	assertContains(t, prompt, "1-2 concise paragraphs by default")
	assertContains(t, prompt, "5 short paragraphs")
	assertContains(t, prompt, "Node IDs must use only letters, numbers, and underscores")
	assertContains(t, prompt, "Do not put raw paths like `/{code}` in edge")
	assertContains(t, prompt, "Every filled `classDef` or `style` must set an explicit high-contrast `color`")
	assertContains(t, prompt, "Use dark text on light fills or white")
	assertContains(t, prompt, "text on dark fills")
	assertContains(t, prompt, `%%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%`)
}

func TestDryRunStringIncludesExecutionSettings(t *testing.T) {
	plan, err := Plan(PlanOptions{
		Prompt:       "Design chat",
		Out:          "designs/chat",
		AgentCommand: "opencode-wrapper",
		Model:        "test-model",
		MaxSteps:     5,
		MaxRetries:   2,
		AccessPolicy: agent.AccessPolicy{
			Profile:    agent.PermissionProfileRestricted,
			ReadScope:  agent.AccessScopeWorkspace,
			WriteScope: agent.AccessScopeArtifact,
			Bash:       agent.PermissionDeny,
			Web:        agent.PermissionDeny,
		},
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	out := plan.DryRunString()
	assertContains(t, out, "workspace: designs/chat")
	assertContains(t, out, "model: test-model")
	assertContains(t, out, "max_steps: 5")
	assertContains(t, out, "max_retries: 2")
	assertContains(t, out, "agent_permissions: restricted")
	assertContains(t, out, "agent_read_scope: workspace")
	assertContains(t, out, "agent_write_scope: artifact")
	assertContains(t, out, "agent_bash: deny")
	assertContains(t, out, "agent_web: deny")
	assertContains(t, out, "requirements -> 01-requirements.yaml")
	assertContains(t, out, "depends_on: manifest")
	assertContains(t, out, "agent: opencode-wrapper run -m test-model")
}

func TestPlanDefaultsRepairModelToGenerationModel(t *testing.T) {
	plan, err := Plan(PlanOptions{
		Prompt: "Design chat",
		Model:  "generation-model",
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	if plan.RepairModel != "generation-model" {
		t.Fatalf("RepairModel = %q, want generation-model", plan.RepairModel)
	}
}

func TestDryRunStringIncludesDistinctRepairModel(t *testing.T) {
	plan, err := Plan(PlanOptions{
		Prompt:       "Design chat",
		Out:          "designs/chat",
		AgentCommand: "opencode-wrapper",
		Model:        "generation-model",
		RepairModel:  "repair-model",
		MaxRetries:   1,
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	out := plan.DryRunString()
	assertContains(t, out, "model: generation-model")
	assertContains(t, out, "repair_model: repair-model")
	assertContains(t, out, "agent: opencode-wrapper run -m generation-model")
	assertContains(t, out, "repair_agent: opencode-wrapper run -m repair-model")
}

func TestDryRunStringShowsRepairModelDefault(t *testing.T) {
	plan, err := Plan(PlanOptions{
		Prompt: "Design chat",
		Model:  "generation-model",
	})
	if err != nil {
		t.Fatalf("planning workflow: %v", err)
	}

	out := plan.DryRunString()
	assertContains(t, out, "repair_model: generation-model (defaults to model)")
}

func mustStage(t *testing.T, name StageName) StageDefinition {
	t.Helper()
	for _, stage := range DefaultStages() {
		if stage.Name == name {
			return stage
		}
	}
	t.Fatalf("stage %q not found", name)
	return StageDefinition{}
}

func stageNames(stages []StageDefinition) []StageName {
	names := make([]StageName, 0, len(stages))
	for _, stage := range stages {
		names = append(names, stage.Name)
	}
	return names
}

func writePromptFile(t *testing.T, dir string, name string, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatalf("writing prompt fixture: %v", err)
	}
}

func assertContains(t *testing.T, got string, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Fatalf("expected %q to contain %q", got, want)
	}
}

func assertNotContains(t *testing.T, got string, want string) {
	t.Helper()
	if strings.Contains(got, want) {
		t.Fatalf("expected %q not to contain %q", got, want)
	}
}
