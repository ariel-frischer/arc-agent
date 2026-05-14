package workflow

import (
	"fmt"
	"path/filepath"

	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func RenderRepairPrompt(stage StageDefinition, plan PlanResult) (string, error) {
	report, _ := arcagent.ValidateFile(filepath.Join(plan.Workspace, stage.ArtifactPath))
	template, err := promptTemplates.ReadFile(filepath.Join("prompts", "repair.md"))
	if err != nil {
		return "", fmt.Errorf("reading repair prompt template: %w", err)
	}
	context, err := priorContext(plan.Workspace, stage.Dependencies)
	if err != nil {
		return "", err
	}
	return renderTemplate(string(template), map[string]string{
		"ArtifactPath":     stage.ArtifactPath,
		"ArtifactContract": stageArtifactContract(stage.ArtifactPath),
		"MaxSteps":         fmt.Sprint(plan.MaxSteps),
		"PriorContext":     context,
		"StageName":        string(stage.Name),
		"UserPrompt":       plan.Prompt,
		"ValidationErrors": validationErrors(report),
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
	return fmt.Sprintf("Generate %s using the arc-agent YAML schema for this artifact.", artifact)
}
