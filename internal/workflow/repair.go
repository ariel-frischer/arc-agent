package workflow

import (
	"fmt"
	"path/filepath"

	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func RenderRepairPrompt(stage StageDefinition, plan PlanResult) (string, error) {
	report, _ := arcagent.ValidateWorkspaceArtifactReferences(plan.Workspace, stage.ArtifactPath)
	template, err := promptTemplates.ReadFile(filepath.Join("prompts", "repair.md"))
	if err != nil {
		return "", fmt.Errorf("reading repair prompt template: %w", err)
	}
	context, err := priorContext(plan.Workspace, stage.Dependencies)
	if err != nil {
		return "", err
	}
	return renderTemplate(helloInterviewPromptContext+"\n\n"+promptOperatingRules+"\n\n"+string(template), map[string]string{
		"ArtifactPath":          stage.ArtifactPath,
		"ArtifactContract":      stageArtifactContract(stage.ArtifactPath),
		"MaxSteps":              fmt.Sprint(plan.MaxSteps),
		"PriorContext":          context,
		"StageName":             string(stage.Name),
		"UserPrompt":            plan.Prompt,
		"ValidationErrors":      validationErrors(report),
		"ValidationInstruction": validationInstruction(stage.ArtifactPath, plan.AccessPolicy.CanRunValidation()),
	}), nil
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
	switch artifact {
	case arcagent.RequirementsFilename:
		return requirementsContract()
	case arcagent.EntitiesFilename:
		return entitiesContract()
	case arcagent.APIFilename:
		return apiContract()
	case arcagent.HighLevelDesignFilename:
		return highLevelDesignContract()
	case arcagent.DeepDivesFilename:
		return deepDivesContract()
	case arcagent.DiagramFilename:
		return diagramContract()
	default:
		return fmt.Sprintf("Generate %s using the arc-agent YAML schema for this artifact.", artifact)
	}
}

func requirementsContract() string {
	return `Generate 01-requirements.yaml with schema_version, problem, functional_requirements, non_functional_requirements, cap_choice, latency_targets, throughput, scalability, durability, out_of_scope, and assumptions.
functional_requirements items use id and description.
non_functional_requirements items use id, category, description, and measurable_target.
cap_choice must be an object with choice and rationale.
latency_targets items use operation and target.`
}

func entitiesContract() string {
	return `Generate 02-entities.yaml with schema_version and entities.
Include 2-8 entities.
Include User unless explicitly out of scope.
Each entity must use name, description, id_field, and fields.
Each field must use name, type, and description.
Use one consistent ID style across entities.
Do not produce a full database schema.`
}

func apiContract() string {
	return `Generate 03-api.yaml with only schema_version, interface_style, and endpoint_groups.
interface_style must be REST, GraphQL, or gRPC.
endpoint_groups items must use name, requirement_ids, and endpoints.
Every endpoint group must include at least one known FR-* requirement_id.
endpoint items must use method, path, description, response, and status_codes.
request and response must be scalar type names, not maps.
response must be a known entity name from 02-entities.yaml, <EntityName>Page, or a name ending in Response.
response must not be a primitive name such as string, object, array, or boolean.
status_codes must be unquoted integers.
Do not use api_endpoints, request_body, path_params, or top-level status_codes.`
}

func highLevelDesignContract() string {
	return `Generate 04-high-level-design.yaml with schema_version, components, data_stores, request_flows, solution_progression, summary, and key_decisions.
components items use name, description, responsibilities, rationale, and operational_concerns; responsibilities and operational_concerns are lists of strings.
data_stores items use name, type, and description only.
request_flows items use name and steps; steps is a list of strings.
solution_progression items use requirement_id, bad, good, and great.
bad, good, and great each use summary and tradeoffs; tradeoffs is a list of strings.
key_decisions must be a list of objects with decision, rationale, and tradeoffs.`
}

func deepDivesContract() string {
	return `Generate 05-deep-dives.yaml with schema_version, deep_dives, and review.
deep_dives items must use id, title, addresses, summary, risks, and mitigations.
addresses must be a list of known FR-* or NFR-* ID strings, not objects.
addresses must not include CAP_choice, categories, bottleneck names, or free-form labels.
risks and mitigations must be lists of strings.
review must use risks, gaps, and assumptions lists for concise design-review notes.`
}

func diagramContract() string {
	return `Generate 06-diagram.yaml with schema_version, title, intent, description, mermaid, referenced_components, and optional notes.
intent must use purpose and constraints. Constraints must preserve one simple left-to-right core architecture diagram; do not add detailed/C4/alternate diagram modes.
mermaid is required and must be a YAML block scalar containing Mermaid syntax using flowchart LR.
The Mermaid block must start with %%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%% so SVG output uses native text.
Do not use diagram, ASCII art, connections, or prose diagrams.
Node IDs must use only letters, numbers, and underscores. Put display text in brackets, like RedirectService[Redirect Service].
Edge labels must be plain text. Do not put raw paths like /{code}, braces, pipes, slashes, or angle brackets in edge labels.
Every filled classDef or style must set an explicit high-contrast color so node text is readable on the fill. Use dark text on light fills or white text on dark fills.
Before finishing, run the validation command from the prompt. Do not install Mermaid CLI, npm packages, or search outside the workspace for rendering tools; the parent arc-agent process performs deterministic Mermaid validation and rendering after the artifact is written.
referenced_components must only list component names from 04-high-level-design.yaml, not data stores or Mermaid-only node labels.
notes, if present, must be a list of strings.`
}
