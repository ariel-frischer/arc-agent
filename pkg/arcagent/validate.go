package arcagent

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	ValidationPass = "pass"
	ValidationFail = "fail"
)

const mermaidValidationTimeout = 15 * time.Second

const (
	MermaidValidationStrict   MermaidValidationMode = "strict"
	MermaidValidationOptional MermaidValidationMode = "optional"
)

var latencyNumberPattern = regexp.MustCompile(`(?i)\b\d+(\.\d+)?\s*(ms|s|sec|secs|second|seconds|millisecond|milliseconds)\b`)

type MermaidValidationMode string

// ValidationOptions controls optional validation behavior. The zero value is strict.
type ValidationOptions struct {
	MermaidValidation MermaidValidationMode
}

// ValidationReport contains deterministic validation results for one artifact or workspace.
type ValidationReport struct {
	Results []ValidationResult
}

func (r ValidationReport) Valid() bool {
	for _, result := range r.Results {
		if result.Status == ValidationFail {
			return false
		}
	}
	return true
}

func (r ValidationReport) Error() string {
	var messages []string
	for _, result := range r.Results {
		if result.Status != ValidationFail {
			continue
		}
		message := fmt.Sprintf("%s: %s: %s", result.Artifact, result.Rule, result.Message)
		if result.Hint != "" {
			message += " (" + result.Hint + ")"
		}
		messages = append(messages, message)
	}
	return strings.Join(messages, "\n")
}

// ValidateFile parses and validates one YAML artifact without invoking an agent.
func ValidateFile(path string) (ValidationReport, error) {
	return ValidateFileWithOptions(path, ValidationOptions{})
}

// ValidateFileWithOptions parses and validates one artifact with explicit validation options.
func ValidateFileWithOptions(path string, options ValidationOptions) (ValidationReport, error) {
	artifact := filepath.Base(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return ValidationReport{}, fmt.Errorf("reading artifact %s: %w", path, err)
	}

	report := ValidationReport{}
	validateArtifact(path, artifact, data, normalizeValidationOptions(options), &report)
	for i := range report.Results {
		if report.Results[i].Path == "" {
			report.Results[i].Path = path
		}
	}
	if report.Valid() {
		report.addPass(artifact)
	}
	return report, nil
}

// ValidateWorkspace validates all MVP YAML artifacts and cross-artifact references.
func ValidateWorkspace(path string) (ValidationReport, error) {
	return ValidateWorkspaceWithOptions(path, ValidationOptions{})
}

// ValidateWorkspaceWithOptions validates a workspace with explicit validation options.
func ValidateWorkspaceWithOptions(path string, options ValidationOptions) (ValidationReport, error) {
	return validateWorkspace(path, true, normalizeValidationOptions(options))
}

// ValidateWorkspaceSources validates MVP YAML artifacts and cross-artifact references.
// It intentionally ignores rendered outputs so stale generated files cannot block regeneration.
func ValidateWorkspaceSources(path string) (ValidationReport, error) {
	return ValidateWorkspaceSourcesWithOptions(path, ValidationOptions{})
}

// ValidateWorkspaceSourcesWithOptions validates source artifacts with explicit validation options.
func ValidateWorkspaceSourcesWithOptions(path string, options ValidationOptions) (ValidationReport, error) {
	return validateWorkspace(path, false, normalizeValidationOptions(options))
}

// ValidateWorkspaceArtifactReferences validates one artifact plus any prior
// artifacts needed to check its cross-artifact references.
func ValidateWorkspaceArtifactReferences(path string, artifact string) (ValidationReport, error) {
	report := ValidationReport{}
	workspace := workspaceArtifacts{}
	options := ValidationOptions{MermaidValidation: MermaidValidationStrict}

	for _, filename := range referenceValidationArtifacts(artifact) {
		if err := loadWorkspaceArtifact(path, filename, options, &workspace, &report); err != nil {
			return ValidationReport{}, err
		}
		if !report.Valid() {
			return report, nil
		}
	}

	switch artifact {
	case APIFilename:
		validateAPIReferences(workspace.API, requirementIDSet(workspace.Requirements), entityNameSet(workspace.Entities), &report)
	case HighLevelDesignFilename:
		validateDesignReferences(workspace.HighLevelDesign, requirementIDSet(workspace.Requirements), &report)
	case DeepDivesFilename:
		validateDeepDiveReferences(workspace.DeepDives, requirementIDSet(workspace.Requirements), &report)
	case DiagramFilename:
		validateDiagramReferences(workspace.Diagram, componentNameSet(workspace.HighLevelDesign), &report)
	}
	if report.Valid() {
		report.addPass(artifact)
	}
	return report, nil
}

func referenceValidationArtifacts(artifact string) []string {
	switch artifact {
	case APIFilename:
		return []string{RequirementsFilename, EntitiesFilename, APIFilename}
	case HighLevelDesignFilename:
		return []string{RequirementsFilename, HighLevelDesignFilename}
	case DeepDivesFilename:
		return []string{RequirementsFilename, DeepDivesFilename}
	case DiagramFilename:
		return []string{HighLevelDesignFilename, DiagramFilename}
	default:
		return []string{artifact}
	}
}

func validateWorkspace(path string, includeRendered bool, options ValidationOptions) (ValidationReport, error) {
	report := ValidationReport{}
	workspace, err := loadWorkspace(path, options, &report)
	if err != nil {
		return ValidationReport{}, err
	}
	if report.Valid() {
		validateWorkspaceManifest(workspace.Manifest, &report)
		validateWorkspaceReferences(workspace, &report)
		if includeRendered {
			validateRenderedMermaid(path, options, &report)
		}
	}
	if report.Valid() {
		report.addPass(filepath.Base(path))
	}
	return report, nil
}

type workspaceArtifacts struct {
	Manifest        Manifest
	Requirements    RequirementsArtifact
	Entities        EntitiesArtifact
	API             APIArtifact
	HighLevelDesign HighLevelDesignArtifact
	DeepDives       DeepDivesArtifact
	Diagram         DiagramArtifact
	HasDeepDives    bool
}

func loadWorkspace(path string, options ValidationOptions, report *ValidationReport) (workspaceArtifacts, error) {
	workspace := workspaceArtifacts{}
	if err := loadWorkspaceArtifact(path, ManifestFilename, options, &workspace, report); err != nil {
		return workspaceArtifacts{}, err
	}
	if !report.Valid() {
		return workspace, nil
	}
	for _, artifact := range requiredWorkspaceArtifacts(workspace.Manifest) {
		if artifact == ManifestFilename {
			continue
		}
		if err := loadWorkspaceArtifact(path, artifact, options, &workspace, report); err != nil {
			return workspaceArtifacts{}, err
		}
	}
	return workspace, nil
}

func requiredWorkspaceArtifacts(manifest Manifest) []string {
	artifacts := []string{ManifestFilename}
	for _, stage := range manifest.Stages {
		if stage.Artifact == "" || stage.Artifact == ManifestFilename {
			continue
		}
		if isSourceArtifact(stage.Artifact) {
			artifacts = append(artifacts, stage.Artifact)
		}
	}
	return artifacts
}

func isSourceArtifact(artifact string) bool {
	for _, spec := range SourceArtifacts {
		if spec.Filename == artifact {
			return true
		}
	}
	return false
}

func validateRenderedMermaid(workspacePath string, options ValidationOptions, report *ValidationReport) {
	path := filepath.Join(workspacePath, MermaidFilename)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		report.addFail(MermaidFilename, "read_file", fmt.Sprintf("reading rendered Mermaid: %v", err))
		return
	}
	validateMermaidSyntax(MermaidFilename, string(data), options, report)
}

func loadWorkspaceArtifact(root string, artifact string, options ValidationOptions, workspace *workspaceArtifacts, report *ValidationReport) error {
	path := filepath.Join(root, artifact)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		report.addFail(artifact, "missing_file", artifact+" is required in the workspace")
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading workspace artifact %s: %w", path, err)
	}

	validateArtifact(path, artifact, data, options, report)
	if !report.Valid() {
		return nil
	}
	return decodeWorkspaceArtifact(artifact, data, workspace)
}

func decodeWorkspaceArtifact(artifact string, data []byte, workspace *workspaceArtifacts) error {
	targets := map[string]any{
		ManifestFilename:        &workspace.Manifest,
		RequirementsFilename:    &workspace.Requirements,
		EntitiesFilename:        &workspace.Entities,
		APIFilename:             &workspace.API,
		HighLevelDesignFilename: &workspace.HighLevelDesign,
		DeepDivesFilename:       &workspace.DeepDives,
		DiagramFilename:         &workspace.Diagram,
	}
	if err := yaml.Unmarshal(data, targets[artifact]); err != nil {
		return fmt.Errorf("decoding validated artifact %s: %w", artifact, err)
	}
	if artifact == DeepDivesFilename {
		workspace.HasDeepDives = true
	}
	return nil
}

func validateArtifact(path string, artifact string, data []byte, options ValidationOptions, report *ValidationReport) {
	if filepath.Ext(artifact) == ".mmd" {
		validateMermaidSyntax(artifact, string(data), options, report)
		return
	}

	switch artifact {
	case ManifestFilename:
		var manifest Manifest
		decodeYAML(artifact, data, &manifest, report, func() { validateManifest(artifact, manifest, report) })
	case RequirementsFilename:
		var item RequirementsArtifact
		decodeYAML(artifact, data, &item, report, func() { validateRequirements(artifact, item, report) })
	case EntitiesFilename:
		var item EntitiesArtifact
		decodeYAML(artifact, data, &item, report, func() { validateEntities(artifact, item, report) })
	case APIFilename:
		var item APIArtifact
		decodeYAML(artifact, data, &item, report, func() { validateAPI(artifact, item, report) })
	case HighLevelDesignFilename:
		var item HighLevelDesignArtifact
		decodeYAML(artifact, data, &item, report, func() { validateHighLevelDesign(artifact, item, report) })
	case DeepDivesFilename:
		var item DeepDivesArtifact
		decodeYAML(artifact, data, &item, report, func() { validateDeepDives(artifact, item, report) })
	case DiagramFilename:
		var item DiagramArtifact
		decodeYAML(artifact, data, &item, report, func() { validateDiagram(artifact, item, options, report) })
	default:
		report.addFail(artifact, "artifact_type", fmt.Sprintf("unsupported artifact filename %q from %s", artifact, path))
	}
}

func decodeYAML[T any](artifact string, data []byte, target *T, report *ValidationReport, validate func()) {
	if err := yaml.Unmarshal(data, target); err != nil {
		report.addFail(artifact, "yaml_syntax", fmt.Sprintf("cannot parse YAML: %v", err))
		return
	}
	validate()
}

func validateManifest(artifact string, item Manifest, report *ValidationReport) {
	requireString(report, artifact, "prompt", item.Prompt)
	requireString(report, artifact, "slug", item.Slug)
	requireString(report, artifact, "tool_version", item.ToolVersion)
	if item.Created.IsZero() {
		report.addFail(artifact, "required", "created is required")
	}
	requireString(report, artifact, "agent.preset", item.Agent.Preset)
	requireString(report, artifact, "agent.model", item.Agent.Model)
	requirePositive(report, artifact, "agent.max_steps", item.Agent.MaxSteps)
	requireMinCount(report, artifact, "stages", len(item.Stages), 6)
	validateManifestStages(artifact, item.Stages, report)
}

func validateManifestStages(artifact string, stages []ManifestStage, report *ValidationReport) {
	seen := map[string]bool{}
	for i, stage := range stages {
		path := fmt.Sprintf("stages[%d]", i)
		requireString(report, artifact, path+".name", stage.Name)
		requireString(report, artifact, path+".artifact", stage.Artifact)
		if !slices.Contains([]string{"pending", "running", "complete", "failed"}, stage.Status) {
			report.addFail(artifact, "enum", path+".status must be pending, running, complete, or failed")
		}
		checkUnique(report, artifact, "unique_id", stage.Name, seen)
	}
}

func validateRequirements(artifact string, item RequirementsArtifact, report *ValidationReport) {
	requireSchemaVersion(report, artifact, item.SchemaVersion)
	requireString(report, artifact, "problem", item.Problem)
	requireMinCount(report, artifact, "functional_requirements", len(item.FunctionalRequirements), 1)
	requireMinCount(report, artifact, "non_functional_requirements", len(item.NonFunctionalRequirements), 1)
	requireString(report, artifact, "cap_choice.choice", item.CAPChoice.Choice)
	requireString(report, artifact, "cap_choice.rationale", item.CAPChoice.Rationale)
	requireString(report, artifact, "throughput", item.Throughput)
	requireString(report, artifact, "scalability", item.Scalability)
	requireString(report, artifact, "durability", item.Durability)
	validateRequirementIDs(artifact, item, report)
	validateLatencyTargets(artifact, item, report)
}

func validateRequirementIDs(artifact string, item RequirementsArtifact, report *ValidationReport) {
	seen := map[string]bool{}
	for i, req := range item.FunctionalRequirements {
		requireString(report, artifact, fmt.Sprintf("functional_requirements[%d].description", i), req.Description)
		checkUnique(report, artifact, "unique_id", req.ID, seen)
	}
	for i, req := range item.NonFunctionalRequirements {
		requireString(report, artifact, fmt.Sprintf("non_functional_requirements[%d].category", i), req.Category)
		requireString(report, artifact, fmt.Sprintf("non_functional_requirements[%d].description", i), req.Description)
		requireString(report, artifact, fmt.Sprintf("non_functional_requirements[%d].measurable_target", i), req.MeasurableTarget)
		checkUnique(report, artifact, "unique_id", req.ID, seen)
	}
}

func validateLatencyTargets(artifact string, item RequirementsArtifact, report *ValidationReport) {
	for i, target := range item.LatencyTargets {
		requireString(report, artifact, fmt.Sprintf("latency_targets[%d].operation", i), target.Operation)
		requireNumericLatency(report, artifact, fmt.Sprintf("latency_targets[%d].target", i), target.Target)
	}
	for i, req := range item.NonFunctionalRequirements {
		if strings.EqualFold(req.Category, "latency") {
			requireNumericLatency(report, artifact, fmt.Sprintf("non_functional_requirements[%d].measurable_target", i), req.MeasurableTarget)
		}
	}
}

func validateEntities(artifact string, item EntitiesArtifact, report *ValidationReport) {
	requireSchemaVersion(report, artifact, item.SchemaVersion)
	requireMinCount(report, artifact, "entities", len(item.Entities), 1)
	seen := map[string]bool{}
	for i, entity := range item.Entities {
		path := fmt.Sprintf("entities[%d]", i)
		requireString(report, artifact, path+".name", entity.Name)
		requireString(report, artifact, path+".description", entity.Description)
		requireString(report, artifact, path+".id_field", entity.IDField)
		requireMinCount(report, artifact, path+".fields", len(entity.Fields), 1)
		checkUnique(report, artifact, "unique_id", entity.Name, seen)
	}
}

func validateAPI(artifact string, item APIArtifact, report *ValidationReport) {
	requireSchemaVersion(report, artifact, item.SchemaVersion)
	if !slices.Contains([]string{"REST", "GraphQL", "gRPC"}, item.InterfaceStyle) {
		report.addFail(artifact, "enum", "interface_style must be REST, GraphQL, or gRPC")
	}
	requireMinCount(report, artifact, "endpoint_groups", len(item.Groups), 1)
	for i, group := range item.Groups {
		validateEndpointGroup(artifact, i, group, report)
	}
}

func validateEndpointGroup(artifact string, index int, group EndpointGroup, report *ValidationReport) {
	path := fmt.Sprintf("endpoint_groups[%d]", index)
	requireString(report, artifact, path+".name", group.Name)
	requireMinCount(report, artifact, path+".requirement_ids", len(group.RequirementIDs), 1)
	requireMinCount(report, artifact, path+".endpoints", len(group.Endpoints), 1)
	for i, endpoint := range group.Endpoints {
		validateEndpoint(artifact, fmt.Sprintf("%s.endpoints[%d]", path, i), endpoint, report)
	}
}

func validateEndpoint(artifact string, path string, endpoint Endpoint, report *ValidationReport) {
	if !slices.Contains([]string{"GET", "POST", "PUT", "PATCH", "DELETE"}, endpoint.Method) {
		report.addFail(artifact, "enum", path+".method must be GET, POST, PUT, PATCH, or DELETE")
	}
	requireString(report, artifact, path+".path", endpoint.Path)
	requireString(report, artifact, path+".description", endpoint.Description)
	requireString(report, artifact, path+".response", endpoint.Response)
	for _, code := range endpoint.StatusCodes {
		if code < 100 || code > 599 {
			report.addFail(artifact, "http_status", fmt.Sprintf("%s.status_codes contains invalid HTTP status %d", path, code))
		}
	}
}

func validateHighLevelDesign(artifact string, item HighLevelDesignArtifact, report *ValidationReport) {
	requireSchemaVersion(report, artifact, item.SchemaVersion)
	requireMinCount(report, artifact, "components", len(item.Components), 1)
	requireMinCount(report, artifact, "request_flows", len(item.RequestFlows), 1)
	requireMinCount(report, artifact, "solution_progression", len(item.SolutionProgression), 1)
	requireString(report, artifact, "summary", item.Summary)
	for i, component := range item.Components {
		requireString(report, artifact, fmt.Sprintf("components[%d].name", i), component.Name)
		requireString(report, artifact, fmt.Sprintf("components[%d].description", i), component.Description)
		requireMinCount(report, artifact, fmt.Sprintf("components[%d].responsibilities", i), len(component.Responsibilities), 1)
		requireString(report, artifact, fmt.Sprintf("components[%d].rationale", i), component.Rationale)
		requireMinCount(report, artifact, fmt.Sprintf("components[%d].operational_concerns", i), len(component.OperationalConcerns), 1)
	}
	for i, solution := range item.SolutionProgression {
		path := fmt.Sprintf("solution_progression[%d]", i)
		validateSolutionTier(artifact, path+".bad", solution.Bad, report)
		validateSolutionTier(artifact, path+".good", solution.Good, report)
		validateSolutionTier(artifact, path+".great", solution.Great, report)
	}
	for i, decision := range item.KeyDecisions {
		path := fmt.Sprintf("key_decisions[%d]", i)
		requireString(report, artifact, path+".decision", decision.Decision)
		requireString(report, artifact, path+".rationale", decision.Rationale)
		requireMinCount(report, artifact, path+".tradeoffs", len(decision.Tradeoffs), 1)
	}
}

func validateSolutionTier(artifact string, path string, tier SolutionTier, report *ValidationReport) {
	requireString(report, artifact, path+".summary", tier.Summary)
	requireMinCount(report, artifact, path+".tradeoffs", len(tier.Tradeoffs), 1)
}

func validateDeepDives(artifact string, item DeepDivesArtifact, report *ValidationReport) {
	requireSchemaVersion(report, artifact, item.SchemaVersion)
	requireMinCount(report, artifact, "deep_dives", len(item.DeepDives), 1)
	for i, dive := range item.DeepDives {
		path := fmt.Sprintf("deep_dives[%d]", i)
		requireString(report, artifact, path+".id", dive.ID)
		requireString(report, artifact, path+".title", dive.Title)
		requireMinCount(report, artifact, path+".addresses", len(dive.Addresses), 1)
		requireString(report, artifact, path+".summary", dive.Summary)
	}
	requireMinCount(report, artifact, "review.risks", len(item.Review.Risks), 1)
	requireMinCount(report, artifact, "review.gaps", len(item.Review.Gaps), 1)
	requireMinCount(report, artifact, "review.assumptions", len(item.Review.Assumptions), 1)
}

func validateDiagram(artifact string, item DiagramArtifact, options ValidationOptions, report *ValidationReport) {
	requireSchemaVersion(report, artifact, item.SchemaVersion)
	requireString(report, artifact, "title", item.Title)
	requireString(report, artifact, "intent.purpose", item.Intent.Purpose)
	requireMinCount(report, artifact, "intent.constraints", len(item.Intent.Constraints), 1)
	requireString(report, artifact, "description", item.Description)
	requireMaxCount(report, artifact, "description paragraphs", len(descriptionParagraphs(item.Description)), 5)
	requireString(report, artifact, "mermaid", item.Mermaid)
	requireMinCount(report, artifact, "referenced_components", len(item.ReferencedComponents), 1)
	requireLeftToRightFlowchart(artifact, item.Mermaid, report)
	validateMermaidSyntax(artifact, item.Mermaid, options, report)
}

func requireLeftToRightFlowchart(artifact string, mermaid string, report *ValidationReport) {
	for _, line := range strings.Split(mermaid, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "%%") {
			continue
		}
		if trimmed == "flowchart LR" {
			return
		}
		report.addFail(artifact, "diagram_direction", "mermaid must use flowchart LR for the single core architecture diagram")
		return
	}
}

func validateMermaidSyntax(artifact string, mermaid string, options ValidationOptions, report *ValidationReport) {
	if options.MermaidValidation == MermaidValidationOptional {
		return
	}
	if strings.TrimSpace(mermaid) == "" {
		return
	}
	if _, err := exec.LookPath("mmdc"); err != nil {
		report.addFail(artifact, "mermaid_validator", "mmdc not found in PATH; install @mermaid-js/mermaid-cli")
		return
	}

	dir, err := os.MkdirTemp("", "arc-agent-mermaid-*")
	if err != nil {
		report.addFail(artifact, "mermaid_validator", fmt.Sprintf("creating temp dir: %v", err))
		return
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()

	input := filepath.Join(dir, "diagram.mmd")
	output := filepath.Join(dir, "diagram.svg")
	if err := os.WriteFile(input, []byte(strings.TrimSpace(mermaid)+"\n"), 0o600); err != nil {
		report.addFail(artifact, "mermaid_validator", fmt.Sprintf("writing temp mermaid file: %v", err))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), mermaidValidationTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "mmdc", "-q", "-i", input, "-o", output).CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(out))
		if message == "" {
			message = err.Error()
		}
		if ctx.Err() == context.DeadlineExceeded {
			message = fmt.Sprintf("mmdc timed out after %s", mermaidValidationTimeout)
		}
		report.addFail(artifact, "mermaid_syntax", message)
	}
}

func normalizeValidationOptions(options ValidationOptions) ValidationOptions {
	if options.MermaidValidation == "" {
		options.MermaidValidation = MermaidValidationStrict
	}
	return options
}

func validateWorkspaceManifest(workspace Manifest, report *ValidationReport) {
	expected := []struct {
		name     string
		artifact string
	}{
		{name: "manifest", artifact: ManifestFilename},
		{name: "requirements", artifact: RequirementsFilename},
		{name: "entities", artifact: EntitiesFilename},
		{name: "api", artifact: APIFilename},
		{name: "high-level-design", artifact: HighLevelDesignFilename},
	}
	if manifestHasStage(workspace, "deep-dives") {
		expected = append(expected, struct {
			name     string
			artifact string
		}{name: "deep-dives", artifact: DeepDivesFilename})
	}
	expected = append(expected, struct {
		name     string
		artifact string
	}{name: "diagram", artifact: DiagramFilename})

	for i, expectedStage := range expected {
		if i >= len(workspace.Stages) {
			report.addFail(ManifestFilename, "stage_order", expectedStage.name+" stage is missing from manifest")
			continue
		}
		stage := workspace.Stages[i]
		validateExpectedStage(expectedStage.name, expectedStage.artifact, stage, report)
	}
}

func manifestHasStage(workspace Manifest, name string) bool {
	for _, stage := range workspace.Stages {
		if stage.Name == name {
			return true
		}
	}
	return false
}

func validateExpectedStage(name string, artifact string, stage ManifestStage, report *ValidationReport) {
	if stage.Name != name {
		report.addFail(ManifestFilename, "stage_order", fmt.Sprintf("expected stage %s but found %s", name, stage.Name))
	}
	if stage.Artifact != artifact {
		report.addFail(ManifestFilename, "stage_artifact", fmt.Sprintf("%s must use artifact %s", name, artifact))
	}
	if stage.Status != "complete" {
		report.addFail(ManifestFilename, "stage_status", fmt.Sprintf("%s stage must be complete", name))
	}
}

func validateWorkspaceReferences(workspace workspaceArtifacts, report *ValidationReport) {
	requirements := requirementIDSet(workspace.Requirements)
	entities := entityNameSet(workspace.Entities)
	components := componentNameSet(workspace.HighLevelDesign)
	validateAPIReferences(workspace.API, requirements, entities, report)
	validateDesignReferences(workspace.HighLevelDesign, requirements, report)
	if workspace.HasDeepDives {
		validateDeepDiveReferences(workspace.DeepDives, requirements, report)
	}
	validateDiagramReferences(workspace.Diagram, components, report)
}

func requirementIDSet(item RequirementsArtifact) map[string]bool {
	ids := map[string]bool{}
	for _, req := range item.FunctionalRequirements {
		ids[req.ID] = true
	}
	for _, req := range item.NonFunctionalRequirements {
		ids[req.ID] = true
	}
	return ids
}

func entityNameSet(item EntitiesArtifact) map[string]bool {
	names := map[string]bool{}
	for _, entity := range item.Entities {
		names[entity.Name] = true
	}
	return names
}

func componentNameSet(item HighLevelDesignArtifact) map[string]bool {
	names := map[string]bool{}
	for _, component := range item.Components {
		names[component.Name] = true
	}
	return names
}

func validateAPIReferences(item APIArtifact, requirements map[string]bool, entities map[string]bool, report *ValidationReport) {
	for _, group := range item.Groups {
		for _, requirementID := range group.RequirementIDs {
			requireKnownReference(report, APIFilename, requirements, requirementID)
		}
		for _, endpoint := range group.Endpoints {
			validateResponseReference(endpoint.Response, entities, report)
		}
	}
}

func validateResponseReference(response string, entities map[string]bool, report *ValidationReport) {
	if entities[response] || response == "" {
		return
	}
	if strings.HasSuffix(response, "Page") && entities[strings.TrimSuffix(response, "Page")] {
		return
	}
	if strings.HasSuffix(response, "Response") {
		return
	}
	requireKnownReference(report, APIFilename, entities, response)
}

func validateDesignReferences(item HighLevelDesignArtifact, requirements map[string]bool, report *ValidationReport) {
	for _, solution := range item.SolutionProgression {
		requireKnownReference(report, HighLevelDesignFilename, requirements, solution.RequirementID)
	}
}

func validateDeepDiveReferences(item DeepDivesArtifact, requirements map[string]bool, report *ValidationReport) {
	for _, dive := range item.DeepDives {
		for _, address := range dive.Addresses {
			requireKnownReference(report, DeepDivesFilename, requirements, address)
		}
	}
}

func validateDiagramReferences(item DiagramArtifact, components map[string]bool, report *ValidationReport) {
	for _, component := range item.ReferencedComponents {
		requireKnownReference(report, DiagramFilename, components, component)
	}
}

func requireKnownReference(report *ValidationReport, artifact string, known map[string]bool, reference string) {
	if !known[reference] {
		report.addFail(artifact, "unknown_reference", reference+" is not defined by prior artifacts")
	}
}

func requireSchemaVersion(report *ValidationReport, artifact string, value string) {
	if value != "1.0" {
		report.addFail(artifact, "schema_version", "schema_version must be 1.0")
	}
}

func requireString(report *ValidationReport, artifact string, field string, value string) {
	if strings.TrimSpace(value) == "" {
		report.addFail(artifact, "required", field+" is required")
	}
}

func requirePositive(report *ValidationReport, artifact string, field string, value int) {
	if value <= 0 {
		report.addFail(artifact, "required", field+" must be greater than zero")
	}
}

func requireMinCount(report *ValidationReport, artifact string, field string, count int, min int) {
	if count < min {
		report.addFail(artifact, "count", fmt.Sprintf("%s must contain at least %d item(s)", field, min))
	}
}

func requireMaxCount(report *ValidationReport, artifact string, field string, count int, max int) {
	if count > max {
		report.addFail(artifact, "max_count", fmt.Sprintf("%s must contain at most %d item(s)", field, max))
	}
}

func requireNumericLatency(report *ValidationReport, artifact string, field string, value string) {
	requireString(report, artifact, field, value)
	if strings.TrimSpace(value) != "" && !latencyNumberPattern.MatchString(value) {
		report.addFail(artifact, "numeric_latency", field+" must include a numeric latency target")
	}
}

func checkUnique(report *ValidationReport, artifact string, rule string, value string, seen map[string]bool) {
	if strings.TrimSpace(value) == "" {
		report.addFail(artifact, "required", "identifier is required")
		return
	}
	if seen[value] {
		report.addFail(artifact, rule, "identifier "+value+" must be unique")
		return
	}
	seen[value] = true
}

func (r *ValidationReport) addPass(artifact string) {
	r.Results = append(r.Results, ValidationResult{Status: ValidationPass, Artifact: artifact})
}

func (r *ValidationReport) addFail(artifact string, rule string, message string) {
	result := ValidationResult{
		Status:   ValidationFail,
		Artifact: artifact,
		Rule:     rule,
		Message:  message,
	}
	populateDiagnostic(&result)
	r.Results = append(r.Results, result)
}

func populateDiagnostic(result *ValidationResult) {
	switch result.Rule {
	case "required":
		if field, ok := strings.CutSuffix(result.Message, " is required"); ok {
			result.Field = field
			result.Expected = "non-empty string"
			result.Hint = "Add " + field
		}
	case "enum":
		if strings.HasPrefix(result.Message, "interface_style must be ") {
			result.Field = "interface_style"
			result.Expected = "one of REST, GraphQL, or gRPC"
			result.Hint = "Use one of REST, GraphQL, or gRPC"
		}
	}
}
