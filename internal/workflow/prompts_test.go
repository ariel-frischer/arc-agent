package workflow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ariel-frischer/arc-agent/internal/agent"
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

	if plan.Workspace != filepath.Join("designs", "url-shortener-bitly-8811d792") {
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

func TestSlugify(t *testing.T) {
	tests := map[string]struct {
		prompt string
		want   string
	}{
		"empty": {
			prompt: "   ",
			want:   "design",
		},
		"short prompt stays readable": {
			prompt: "Design chat",
			want:   "design-chat",
		},
		"long prompt uses meaningful words and hash": {
			prompt: "Design a URL shortener like Bitly",
			want:   "url-shortener-bitly-8811d792",
		},
		"long prompt falls back when every word is ignored": {
			prompt: "Design and build with the",
			want:   "design-and-build-64ce7301",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := Slugify(test.prompt); got != test.want {
				t.Fatalf("Slugify(%q) = %q, want %q", test.prompt, got, test.want)
			}
		})
	}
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

func TestReferenceContextSelectsURLShortenerPatterns(t *testing.T) {
	context := referenceContextForStage(StageHighLevelDesign, "Design a URL shortener like Bitly")

	assertContains(t, context, "Selected Hello Interview references:")
	assertContains(t, context, "Reference: URL Shortener / Bitly")
	assertContains(t, context, "Reference: Scaling Reads")
	assertContains(t, context, "Great: regional redirect services")
	assertContains(t, context, "cache/CDN")
	assertNotContains(t, context, "Reference: Handling Large Blobs")
}

func TestReferenceContextSelectsLargeBlobPatterns(t *testing.T) {
	context := referenceContextForStage(StageHighLevelDesign, "Design Dropbox file upload, download, and sharing")

	assertContains(t, context, "Reference: Handling Large Blobs")
	assertContains(t, context, "Reference: Dropbox-style File Storage")
	assertContains(t, context, "presigned")
	assertContains(t, context, "multipart")
	assertNotContains(t, context, "Reference: URL Shortener / Bitly")
}

func TestReferenceContextIsStageSpecific(t *testing.T) {
	requirements := referenceContextForStage(StageRequirements, "Design a URL shortener like Bitly")
	deepDives := referenceContextForStage(StageDeepDives, "Design a URL shortener like Bitly")
	diagram := referenceContextForStage(StageDiagram, "Design a URL shortener like Bitly")
	repair := referenceContextForStage(StageName("repair"), "Design a URL shortener like Bitly")

	assertContains(t, requirements, "Stage emphasis: infer workload shape")
	assertContains(t, deepDives, "Stage emphasis: turn selected references into concrete probes")
	assertContains(t, diagram, "Stage emphasis: translate selected references into visible architecture")
	if strings.TrimSpace(repair) != "(none)" {
		t.Fatalf("repair reference context = %q, want (none)", repair)
	}
}

func TestRenderStagePromptIncludesDeterministicReferenceContext(t *testing.T) {
	prompt, err := RenderStagePrompt(mustStage(t, StageHighLevelDesign), PromptOptions{
		Workspace:   filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"),
		UserPrompt:  "Design a URL shortener like Bitly",
		MaxSteps:    13,
		CanValidate: true,
	})
	if err != nil {
		t.Fatalf("rendering prompt: %v", err)
	}

	assertContains(t, prompt, "Selected Hello Interview references:")
	assertContains(t, prompt, "Reference: URL Shortener / Bitly")
	assertContains(t, prompt, "Reference: Scaling Reads")
	assertContains(t, prompt, "Use this deterministic reference context as inspiration")
	assertContains(t, prompt, "Do not rely on agent-side searching, external docs, or skill invocation")
}

func TestRenderStagePromptIncludesPromptingBestPracticeGuards(t *testing.T) {
	prompt, err := RenderStagePrompt(mustStage(t, StageHighLevelDesign), PromptOptions{
		Workspace:   filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"),
		UserPrompt:  "Design a URL shortener like Bitly",
		MaxSteps:    13,
		CanValidate: true,
	})
	if err != nil {
		t.Fatalf("rendering prompt: %v", err)
	}

	assertContains(t, prompt, "Instruction priority:")
	assertContains(t, prompt, "Artifact contract and validation rules override all examples")
	assertContains(t, prompt, "Prior validated YAML is the source of truth")
	assertContains(t, prompt, "Reference context is pattern guidance only")
	assertContains(t, prompt, "Resolve conflicts by preserving valid prior artifacts")
	assertContains(t, prompt, "Do not expose chain-of-thought")
	assertContains(t, prompt, "Before finishing, privately check")
}

func TestRenderStagePromptsPreserveCoreContracts(t *testing.T) {
	workspace := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	tests := map[StageName]struct {
		artifact string
		want     []string
	}{
		StageRequirements: {
			artifact: "01-requirements.yaml",
			want: []string{
				"Use exactly these top-level keys:",
				"`schema_version`, `problem`, `functional_requirements`",
				"`non_functional_requirements`, `cap_choice`, `latency_targets`, `throughput`",
				"`functional_requirements` must be a list of objects with only `id` and",
				"`cap_choice` must be an object, not a scalar string",
				"`latency_targets` must be a list of objects with `operation` and `target`",
			},
		},
		StageEntities: {
			artifact: "02-entities.yaml",
			want: []string{
				"Produce YAML matching the entities contract:",
				"- `schema_version`",
				"- 2-8 `entities`",
				"- include `User` unless explicitly out of scope",
				"- each entity has `name`, `description`, `id_field`, and focused `fields`",
				"- use one consistent ID style across entities",
			},
		},
		StageAPI: {
			artifact: "03-api.yaml",
			want: []string{
				"Use exactly these top-level keys: `schema_version`, `interface_style`",
				"`endpoint_groups` must be a list of objects with `name`, `requirement_ids`",
				"Every endpoint group must include at least one known functional requirement ID",
				"Every endpoint must include `method`, `path`, `description`, `response`, and",
				"`response` must resolve during workspace validation",
				"essential semantics in the endpoint description",
				"Do not use alternate keys such as `api_endpoints`, `request_body`",
			},
		},
		StageHighLevelDesign: {
			artifact: "04-high-level-design.yaml",
			want: []string{
				"Use exactly these top-level keys: `schema_version`, `components`",
				"`data_stores`, `request_flows`, `solution_progression`, `summary`",
				"`components` items must use `name`, `description`, `responsibilities`",
				"`data_stores` items must use only `name`, `type`, and `description`",
				"`solution_progression` must cover every functional requirement",
				"specific correctness mechanism",
				"same transaction, implemented with an outbox",
				"`key_decisions` must be a list of objects with `decision`, `rationale`, and",
			},
		},
		StageDeepDives: {
			artifact: "05-deep-dives.yaml",
			want: []string{
				"Use exactly these top-level keys: `schema_version`, `deep_dives`, `review`",
				"Include 2-3 `deep_dives`",
				"Each deep dive item must use `id`, `title`, `addresses`, `summary`, `risks`",
				"`addresses` must be a list of strings containing known FR-* or NFR-* IDs",
				"Every `addresses` value must appear exactly in prior requirements",
				"`review` must be a concise wrap section with `risks`, `gaps`, and",
			},
		},
		StageDiagram: {
			artifact: "06-diagram.yaml",
			want: []string{
				"Use exactly these top-level keys: `schema_version`, `title`, `intent`",
				"`description`, `mermaid`, `referenced_components`, and optional `notes`",
				"`intent` is required and must use `purpose` and `constraints`",
				"`mermaid` is required and must be a YAML block scalar containing Mermaid",
				"Use `flowchart LR` for the single left-to-right primary flow",
				"parent `arc-agent` process performs deterministic",
			},
		},
	}

	for name, tt := range tests {
		t.Run(string(name), func(t *testing.T) {
			prompt, err := RenderStagePrompt(mustStage(t, name), PromptOptions{
				Workspace:   workspace,
				UserPrompt:  "Design a URL shortener like Bitly",
				MaxSteps:    13,
				CanValidate: true,
			})
			if err != nil {
				t.Fatalf("rendering prompt: %v", err)
			}

			assertContains(t, prompt, "Work non-interactively.")
			assertContains(t, prompt, "Use at most 13 agent steps.")
			assertContains(t, prompt, "Write ONLY `"+tt.artifact+"`.")
			assertContains(t, prompt, "Do not proceed to another stage.")
			assertContains(t, prompt, "Do not generate markdown.")
			assertContains(t, prompt, "Do not claim success unless the file was written and validated.")
			assertContains(t, prompt, "arc-agent validate "+tt.artifact)
			assertExactCount(t, prompt, "Write ONLY `", 1)
			for _, want := range tt.want {
				assertContains(t, prompt, want)
			}
		})
	}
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
	assertContains(t, prompt, "Instruction priority:")
	assertContains(t, prompt, "Validation errors to fix:")
	assertContains(t, prompt, "Reference solution shapes to imitate:")
	assertContains(t, prompt, "Generate 02-entities.yaml with schema_version and entities.")
	assertContains(t, prompt, "Include User unless explicitly out of scope.")
	assertContains(t, prompt, "Make the smallest repair")
	assertContains(t, prompt, "Before finishing, privately check")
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

func TestRenderRepairPromptsPreserveCoreContracts(t *testing.T) {
	workspace := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	tests := map[StageName]struct {
		artifact string
		want     []string
	}{
		StageRequirements: {
			artifact: "01-requirements.yaml",
			want: []string{
				"Generate 01-requirements.yaml with schema_version, problem, functional_requirements",
				"functional_requirements items use id and description",
				"cap_choice must be an object with choice and rationale",
			},
		},
		StageEntities: {
			artifact: "02-entities.yaml",
			want: []string{
				"Generate 02-entities.yaml with schema_version and entities",
				"Include User unless explicitly out of scope",
				"Do not produce a full database schema",
			},
		},
		StageAPI: {
			artifact: "03-api.yaml",
			want: []string{
				"Generate 03-api.yaml with only schema_version, interface_style, and endpoint_groups",
				"Every endpoint group must include at least one known FR-* requirement_id",
				"Do not use api_endpoints, request_body, path_params, or top-level status_codes",
			},
		},
		StageHighLevelDesign: {
			artifact: "04-high-level-design.yaml",
			want: []string{
				"Generate 04-high-level-design.yaml with schema_version, components, data_stores",
				"solution_progression items use requirement_id, bad, good, and great",
				"key_decisions must be a list of objects with decision, rationale, and tradeoffs",
			},
		},
		StageDeepDives: {
			artifact: "05-deep-dives.yaml",
			want: []string{
				"Generate 05-deep-dives.yaml with schema_version, deep_dives, and review",
				"addresses must be a list of known FR-* or NFR-* ID strings, not objects",
				"review must use risks, gaps, and assumptions lists for concise design-review notes",
			},
		},
		StageDiagram: {
			artifact: "06-diagram.yaml",
			want: []string{
				"Generate 06-diagram.yaml with schema_version, title, intent, description, mermaid",
				"The Mermaid block must start with %%{init:",
				"Do not install Mermaid CLI, npm packages, or search outside the workspace",
			},
		},
	}

	for name, tt := range tests {
		t.Run(string(name), func(t *testing.T) {
			stage := mustStage(t, name)
			plan := PlanResult{
				Prompt:    "Design a URL shortener like Bitly",
				Workspace: workspace,
				MaxSteps:  9,
				AccessPolicy: agent.AccessPolicy{
					Bash: agent.PermissionAllow,
				},
			}

			prompt, err := RenderRepairPrompt(stage, plan)
			if err != nil {
				t.Fatalf("rendering repair prompt: %v", err)
			}

			assertContains(t, prompt, "You are repairing one invalid arc-agent artifact.")
			assertContains(t, prompt, "Work non-interactively.")
			assertContains(t, prompt, "Use at most 9 agent steps.")
			assertContains(t, prompt, "Stage: "+string(name))
			assertContains(t, prompt, "Write ONLY `"+tt.artifact+"`.")
			assertContains(t, prompt, "Do not proceed to another stage.")
			assertContains(t, prompt, "Do not generate markdown unless the requested artifact contract requires it.")
			assertContains(t, prompt, "Do not claim success unless the file was written and validated.")
			assertContains(t, prompt, "After writing `"+tt.artifact+"`, run `arc-agent validate "+tt.artifact+"`")
			assertContains(t, prompt, "Expected artifact contract:")
			assertContains(t, prompt, "Validation errors to fix:")
			assertExactCount(t, prompt, "Write ONLY `", 1)
			for _, want := range tt.want {
				assertContains(t, prompt, want)
			}
		})
	}
}

func TestRenderDiagramPromptKeepsMermaidValidationInParentProcess(t *testing.T) {
	prompt, err := RenderStagePrompt(mustStage(t, StageDiagram), PromptOptions{
		Workspace:   filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"),
		UserPrompt:  "Design a URL shortener like Bitly",
		MaxSteps:    50,
		CanValidate: true,
	})
	if err != nil {
		t.Fatalf("rendering diagram prompt: %v", err)
	}

	assertContains(t, prompt, "arc-agent validate 06-diagram.yaml")
	assertContains(t, prompt, "not install Mermaid CLI")
	assertContains(t, prompt, "search outside the workspace")
	assertContains(t, prompt, "parent `arc-agent` process performs deterministic")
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
	assertContains(t, out, "agent_context_scope: workspace")
	assertContains(t, out, "agent_bash: deny")
	assertContains(t, out, "agent_web: deny")
	assertContains(t, out, "requirements -> 01-requirements.yaml")
	assertContains(t, out, "depends_on: manifest")
	assertContains(t, out, "agent: opencode-wrapper run --dir ")
	assertContains(t, out, "-m test-model")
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
	assertContains(t, out, "agent: opencode-wrapper run --dir ")
	assertContains(t, out, "-m generation-model")
	assertContains(t, out, "repair_agent: opencode-wrapper run --dir ")
	assertContains(t, out, "-m repair-model")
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

func assertExactCount(t *testing.T, got string, want string, count int) {
	t.Helper()
	if occurrences := strings.Count(got, want); occurrences != count {
		t.Fatalf("expected %q to contain %q %d times, got %d", got, want, count, occurrences)
	}
}
