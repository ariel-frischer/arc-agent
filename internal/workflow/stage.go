package workflow

import "gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"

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

func DefaultStages() []StageDefinition {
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
		agentStage(
			StageDeepDives,
			arcagent.DeepDivesFilename,
			"deep_dives.md",
			StageRequirements,
			StageEntities,
			StageAPI,
			StageHighLevelDesign,
		),
		agentStage(
			StageDiagram,
			arcagent.DiagramFilename,
			"diagram.md",
			StageRequirements,
			StageEntities,
			StageAPI,
			StageHighLevelDesign,
			StageDeepDives,
		),
		assembleStage(),
	}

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
		DefaultMaxSteps: 8,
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
