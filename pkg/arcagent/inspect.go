package arcagent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// InspectionOptions controls workspace inspection behavior.
type InspectionOptions struct {
	ValidationOptions ValidationOptions
}

// WorkspaceInspection summarizes the actionable state of a design workspace.
type WorkspaceInspection struct {
	Workspace       string                 `json:"workspace"`
	Manifest        ManifestInspection     `json:"manifest"`
	Validation      ValidationInspection   `json:"validation"`
	RenderedOutputs []RenderedOutputStatus `json:"rendered_outputs"`
	Resume          ResumeInspection       `json:"resume"`
	NextAction      string                 `json:"next_action"`
}

type ManifestInspection struct {
	Prompt string            `json:"prompt,omitempty"`
	Slug   string            `json:"slug,omitempty"`
	Stages []StageInspection `json:"stages"`
	Counts map[string]int    `json:"counts"`
}

type StageInspection struct {
	Name             string `json:"name"`
	Artifact         string `json:"artifact"`
	Status           string `json:"status"`
	ValidationStatus string `json:"validation_status,omitempty"`
}

type ValidationInspection struct {
	Valid    bool               `json:"valid"`
	Failures []ValidationResult `json:"failures,omitempty"`
}

type RenderedOutputStatus struct {
	Filename string `json:"filename"`
	Present  bool   `json:"present"`
	Size     int64  `json:"size,omitempty"`
}

type ResumeInspection struct {
	Stage  string `json:"stage,omitempty"`
	Reason string `json:"reason"`
}

// InspectWorkspace reads a design workspace and returns manifest, validation,
// rendered-output, and resume-point state without invoking an agent.
func InspectWorkspace(path string, options InspectionOptions) (WorkspaceInspection, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return WorkspaceInspection{}, fmt.Errorf("%s does not exist", path)
	}
	if err != nil {
		return WorkspaceInspection{}, fmt.Errorf("stat %s: %w", path, err)
	}
	if !info.IsDir() {
		return WorkspaceInspection{}, fmt.Errorf("%s is not a workspace directory", path)
	}

	manifest, err := loadInspectionManifest(filepath.Join(path, ManifestFilename))
	if err != nil {
		return WorkspaceInspection{}, err
	}
	validationReport, err := ValidateWorkspaceSourcesWithOptions(path, options.ValidationOptions)
	if err != nil {
		return WorkspaceInspection{}, fmt.Errorf("validating workspace sources: %w", err)
	}

	inspection := WorkspaceInspection{
		Workspace:       path,
		Manifest:        inspectManifest(manifest),
		Validation:      inspectValidation(validationReport),
		RenderedOutputs: inspectRenderedOutputs(path),
		Resume:          inspectResume(path, manifest, options.ValidationOptions),
	}
	inspection.NextAction = nextInspectionAction(inspection)
	return inspection, nil
}

func loadInspectionManifest(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("reading manifest %s: %w", path, err)
	}

	var manifest Manifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("decoding manifest %s: %w", path, err)
	}
	return manifest, nil
}

func inspectManifest(manifest Manifest) ManifestInspection {
	stages := make([]StageInspection, 0, len(manifest.Stages))
	counts := map[string]int{}
	for _, stage := range manifest.Stages {
		validationStatus := ""
		if stage.ValidationResult != nil {
			validationStatus = stage.ValidationResult.Status
		}
		stages = append(stages, StageInspection{
			Name:             stage.Name,
			Artifact:         stage.Artifact,
			Status:           stage.Status,
			ValidationStatus: validationStatus,
		})
		counts[stage.Status]++
	}
	return ManifestInspection{
		Prompt: manifest.Prompt,
		Slug:   manifest.Slug,
		Stages: stages,
		Counts: counts,
	}
}

func inspectValidation(report ValidationReport) ValidationInspection {
	failures := make([]ValidationResult, 0)
	for _, result := range report.Results {
		if result.Status == ValidationFail {
			failures = append(failures, result)
		}
	}
	return ValidationInspection{
		Valid:    report.Valid(),
		Failures: failures,
	}
}

func inspectRenderedOutputs(workspace string) []RenderedOutputStatus {
	outputs := make([]RenderedOutputStatus, 0, len(MVPArtifacts)-len(SourceArtifacts))
	for _, artifact := range MVPArtifacts {
		if artifact.Source {
			continue
		}
		path := filepath.Join(workspace, artifact.Filename)
		info, err := os.Stat(path)
		status := RenderedOutputStatus{Filename: artifact.Filename}
		if err == nil && !info.IsDir() {
			status.Present = true
			status.Size = info.Size()
		}
		outputs = append(outputs, status)
	}
	return outputs
}

func inspectResume(workspace string, manifest Manifest, options ValidationOptions) ResumeInspection {
	for _, expected := range inspectResumeStages(manifest) {
		stage, ok := manifestStageByName(manifest, expected.name)
		if !ok {
			return ResumeInspection{Stage: expected.name, Reason: "missing from manifest"}
		}
		if stage.Status != "complete" {
			return ResumeInspection{Stage: stage.Name, Reason: stage.Status + " status"}
		}
		report, err := ValidateWorkspaceArtifactReferencesWithOptions(workspace, expected.artifact, options)
		if err != nil {
			return ResumeInspection{Stage: stage.Name, Reason: fmt.Sprintf("invalid completed artifact: %v", err)}
		}
		if !report.Valid() {
			return ResumeInspection{Stage: stage.Name, Reason: "invalid completed artifact: " + report.Error()}
		}
	}
	return ResumeInspection{Reason: "workspace already complete"}
}

func inspectResumeStages(manifest Manifest) []struct {
	name     string
	artifact string
} {
	stages := []struct {
		name     string
		artifact string
	}{
		{name: "requirements", artifact: RequirementsFilename},
		{name: "entities", artifact: EntitiesFilename},
		{name: "api", artifact: APIFilename},
		{name: "high-level-design", artifact: HighLevelDesignFilename},
	}
	if manifestHasNamedStage(manifest, "deep-dives") {
		stages = append(stages, struct {
			name     string
			artifact string
		}{name: "deep-dives", artifact: DeepDivesFilename})
	}
	return append(stages, struct {
		name     string
		artifact string
	}{name: "diagram", artifact: DiagramFilename})
}

func manifestHasNamedStage(manifest Manifest, name string) bool {
	_, ok := manifestStageByName(manifest, name)
	return ok
}

func manifestStageByName(manifest Manifest, name string) (ManifestStage, bool) {
	for _, stage := range manifest.Stages {
		if stage.Name == name {
			return stage, true
		}
	}
	return ManifestStage{}, false
}

func nextInspectionAction(inspection WorkspaceInspection) string {
	if inspection.Resume.Stage != "" {
		return fmt.Sprintf("fix %s, then run arc-agent new --out %s --from-stage %s", resumeArtifact(inspection), inspection.Workspace, inspection.Resume.Stage)
	}
	if !inspection.Validation.Valid {
		return "fix validation failures, then run arc-agent validate " + inspection.Workspace
	}
	if missingRenderedOutputs(inspection.RenderedOutputs) {
		return "run arc-agent render " + inspection.Workspace + " --format all"
	}
	return "workspace complete; no action needed"
}

func resumeArtifact(inspection WorkspaceInspection) string {
	for _, stage := range inspection.Manifest.Stages {
		if stage.Name == inspection.Resume.Stage && stage.Artifact != "" {
			return stage.Artifact
		}
	}
	return inspection.Resume.Stage
}

func missingRenderedOutputs(outputs []RenderedOutputStatus) bool {
	for _, output := range outputs {
		if (output.Filename == MarkdownFilename || output.Filename == MermaidFilename) && !output.Present {
			return true
		}
	}
	return false
}

func (i WorkspaceInspection) StageCountSummary() string {
	parts := make([]string, 0, 4)
	for _, status := range []string{"complete", "pending", "running", "failed"} {
		if count := i.Manifest.Counts[status]; count > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", count, status))
		}
	}
	if len(parts) == 0 {
		return "0 stages"
	}
	return fmt.Sprintf("%d stages (%s)", len(i.Manifest.Stages), strings.Join(parts, ", "))
}
