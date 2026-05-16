package workflow

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/ariel-frischer/arc-agent/internal/agent"
	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
)

const (
	StageStatusPending  = "pending"
	StageStatusRunning  = "running"
	StageStatusComplete = "complete"
	StageStatusFailed   = "failed"
)

type ManifestOptions struct {
	Prompt      string
	Slug        string
	Created     time.Time
	ToolVersion string
	AgentName   agent.Name
	Command     string
	Model       string
	MaxSteps    int
	Stages      []StageDefinition
}

func NewManifest(opts ManifestOptions) arcagent.Manifest {
	created := opts.Created
	if created.IsZero() {
		created = time.Now().UTC()
	}

	return arcagent.Manifest{
		Prompt:      opts.Prompt,
		Slug:        opts.Slug,
		Created:     created,
		ToolVersion: opts.ToolVersion,
		Agent: arcagent.AgentSettings{
			Preset:   agent.DefaultPreset,
			Name:     string(agent.EffectiveName(string(opts.AgentName))),
			Command:  opts.Command,
			Model:    agent.EffectiveModel(opts.Model),
			MaxSteps: agent.EffectiveMaxSteps(opts.MaxSteps),
		},
		Stages: initialManifestStages(opts.Stages),
	}
}

func SaveManifest(path string, manifest arcagent.Manifest) error {
	data, err := yaml.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("encoding manifest: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("writing manifest %s: %w", path, err)
	}
	return nil
}

func LoadManifest(path string) (arcagent.Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return arcagent.Manifest{}, fmt.Errorf("reading manifest %s: %w", path, err)
	}

	var manifest arcagent.Manifest
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return arcagent.Manifest{}, fmt.Errorf("decoding manifest %s: %w", path, err)
	}
	return manifest, nil
}

func SetStageRunning(manifest *arcagent.Manifest, name StageName) error {
	return updateManifestStage(manifest, name, StageStatusRunning, nil)
}

func SetStageComplete(manifest *arcagent.Manifest, name StageName, result arcagent.ValidationResult) error {
	return updateManifestStage(manifest, name, StageStatusComplete, &result)
}

func SetStageFailed(manifest *arcagent.Manifest, name StageName, result arcagent.ValidationResult) error {
	return updateManifestStage(manifest, name, StageStatusFailed, &result)
}

func StageStatus(manifest arcagent.Manifest, name StageName) (string, error) {
	index, err := manifestStageIndex(manifest, name)
	if err != nil {
		return "", err
	}
	return manifest.Stages[index].Status, nil
}

func initialManifestStages(stages []StageDefinition) []arcagent.ManifestStage {
	if len(stages) == 0 {
		stages = WorkflowStages(WorkflowStageOptions{})
	}
	items := make([]arcagent.ManifestStage, 0, len(stages)-1)
	for _, stage := range stages {
		if stage.Name == StageAssemble {
			continue
		}
		status := StageStatusPending
		result := (*arcagent.ValidationResult)(nil)
		if stage.Name == StageManifest {
			status = StageStatusComplete
			result = &arcagent.ValidationResult{Status: arcagent.ValidationPass}
		}
		items = append(items, arcagent.ManifestStage{
			Name:             string(stage.Name),
			Status:           status,
			Artifact:         stage.ArtifactPath,
			Dependencies:     stageDependencyNames(stage.Dependencies),
			ValidationResult: result,
		})
	}
	return items
}

func updateManifestStage(
	manifest *arcagent.Manifest,
	name StageName,
	status string,
	result *arcagent.ValidationResult,
) error {
	index, err := manifestStageIndex(*manifest, name)
	if err != nil {
		return err
	}
	manifest.Stages[index].Status = status
	manifest.Stages[index].ValidationResult = result
	return nil
}

func manifestStageIndex(manifest arcagent.Manifest, name StageName) (int, error) {
	for i, stage := range manifest.Stages {
		if stage.Name == string(name) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("manifest has no stage %q", name)
}

func stageDependencyNames(stages []StageName) []string {
	names := make([]string, 0, len(stages))
	for _, stage := range stages {
		names = append(names, string(stage))
	}
	return names
}
