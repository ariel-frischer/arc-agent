package workflow

import (
	"github.com/ariel-frischer/arc-agent/internal/agent"
	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
)

type StageName string

const (
	StageManifest        StageName = "manifest"
	StageRequirements    StageName = "requirements"
	StageEntities        StageName = "entities"
	StageAPI             StageName = "api"
	StageHighLevelDesign StageName = "high-level-design"
	StageDeepDives       StageName = "deep-dives"
	StageDiagram         StageName = "diagram"
	StageAssemble        StageName = "assemble"
)

type StageDefinition struct {
	Name            StageName
	ArtifactPath    string
	Dependencies    []StageName
	DefaultMaxSteps int
	AgentGenerated  bool
	PromptTemplate  string
}

type WorkflowStageOptions struct {
	IncludeDeepDives bool
}

func DefaultStages() []StageDefinition {
	return WorkflowStages(WorkflowStageOptions{IncludeDeepDives: true})
}

func WorkflowStages(opts WorkflowStageOptions) []StageDefinition {
	stages := []StageDefinition{
		manifestStage(),
		agentStage(StageRequirements, arcagent.RequirementsFilename, "requirements.md", StageManifest),
		agentStage(StageEntities, arcagent.EntitiesFilename, "entities.md", StageRequirements),
		agentStage(StageAPI, arcagent.APIFilename, "api.md", StageRequirements, StageEntities),
		agentStage(
			StageHighLevelDesign,
			arcagent.HighLevelDesignFilename,
			"high_level_design.md",
			StageRequirements,
			StageEntities,
			StageAPI,
		),
	}

	if opts.IncludeDeepDives {
		stages = append(stages,
			agentStage(
				StageDeepDives,
				arcagent.DeepDivesFilename,
				"deep_dives.md",
				StageRequirements,
				StageEntities,
				StageAPI,
				StageHighLevelDesign,
			),
		)
	}

	diagramDependencies := []StageName{StageRequirements, StageEntities, StageAPI, StageHighLevelDesign}
	if opts.IncludeDeepDives {
		diagramDependencies = append(diagramDependencies, StageDeepDives)
	}

	stages = append(stages,
		agentStage(
			StageDiagram,
			arcagent.DiagramFilename,
			"diagram.md",
			diagramDependencies...,
		),
		assembleStage(),
	)

	return stages
}

func manifestStage() StageDefinition {
	return StageDefinition{
		Name:            StageManifest,
		ArtifactPath:    arcagent.ManifestFilename,
		DefaultMaxSteps: 0,
	}
}

func agentStage(
	name StageName,
	artifactPath string,
	promptTemplate string,
	dependencies ...StageName,
) StageDefinition {
	return StageDefinition{
		Name:            name,
		ArtifactPath:    artifactPath,
		Dependencies:    dependencies,
		DefaultMaxSteps: agent.DefaultMaxSteps,
		AgentGenerated:  true,
		PromptTemplate:  promptTemplate,
	}
}

func assembleStage() StageDefinition {
	return StageDefinition{
		Name:            StageAssemble,
		ArtifactPath:    arcagent.MarkdownFilename,
		Dependencies:    []StageName{StageDiagram},
		DefaultMaxSteps: 0,
	}
}

func FindStage(name StageName) (StageDefinition, bool) {
	for _, stage := range DefaultStages() {
		if stage.Name == name {
			return stage, true
		}
	}

	return StageDefinition{}, false
}
