package workflow

import (
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gitlab.com/ariel-frischer/arc-agent/internal/agent"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

//go:embed prompts/*.md
var promptTemplates embed.FS

type PlanOptions struct {
	Prompt                 string
	Out                    string
	Runner                 string
	AgentName              agent.Name
	AgentCommand           string
	Model                  string
	RepairModel            string
	MaxSteps               int
	MaxRetries             int
	FromStage              string
	Restart                bool
	IncludeDeepDives       bool
	RenderExcalidraw       bool
	ExcalidrawImageOptions arcagent.ExcalidrawImageRenderOptions
	AgentOutput            *bool
	AccessPolicy           agent.AccessPolicy
	AgentContextScope      agent.ContextScope
	CodexOutput            agent.CodexOutputOptions
	CleanOutput            agent.CleanOutputOptions
}

type PlanResult struct {
	Prompt                 string
	Workspace              string
	Slug                   string
	Runner                 string
	AgentName              agent.Name
	AgentCommand           string
	Model                  string
	RepairModel            string
	MaxSteps               int
	MaxRetries             int
	FromStage              StageName
	Restart                bool
	Stages                 []StageDefinition
	IncludeDeepDives       bool
	RenderExcalidraw       bool
	ExcalidrawImageOptions arcagent.ExcalidrawImageRenderOptions
	AgentOutput            bool
	AccessPolicy           agent.AccessPolicy
	AgentContextScope      agent.ContextScope
	CodexOutput            agent.CodexOutputOptions
	CleanOutput            agent.CleanOutputOptions
}

type PromptOptions struct {
	Workspace   string
	UserPrompt  string
	MaxSteps    int
	CanValidate bool
}

func Plan(opts PlanOptions) (PlanResult, error) {
	prompt := strings.TrimSpace(opts.Prompt)
	if prompt == "" {
		return PlanResult{}, fmt.Errorf("prompt is required")
	}

	fromStage, err := parseFromStage(opts.FromStage)
	if err != nil {
		return PlanResult{}, err
	}
	runner := effectiveRunner(opts.Runner)
	if runner != "agent" && runner != DirectRunnerName {
		return PlanResult{}, fmt.Errorf("unknown runner %q (valid runners: agent, direct)", opts.Runner)
	}

	slug := Slugify(prompt)
	workspace := opts.Out
	if strings.TrimSpace(workspace) == "" {
		workspace = filepath.Join("designs", slug)
	}

	model := agent.EffectiveModel(opts.Model)
	if runner == DirectRunnerName && strings.TrimSpace(opts.Model) == "" {
		model = DefaultDirectModel
	}
	repairModel := strings.TrimSpace(opts.RepairModel)
	if repairModel == "" {
		repairModel = model
	}

	accessPolicy := effectivePlanAccessPolicy(opts.AccessPolicy)
	if accessPolicy.Workspace == "" {
		accessPolicy.Workspace = workspace
	}
	agentName := agent.EffectiveName(string(opts.AgentName))
	provider, err := agent.Get(agentName)
	if err != nil {
		return PlanResult{}, err
	}
	contextScope := agent.EffectiveContextScope(opts.AgentContextScope)
	if !agent.ValidContextScope(contextScope) {
		return PlanResult{}, fmt.Errorf("unknown agent context scope %q (valid: workspace, cwd)", opts.AgentContextScope)
	}

	return PlanResult{
		Prompt:                 prompt,
		Workspace:              workspace,
		Slug:                   slug,
		Runner:                 runner,
		AgentName:              agentName,
		AgentCommand:           agent.EffectiveProviderCommand(provider, opts.AgentCommand),
		Model:                  model,
		RepairModel:            repairModel,
		MaxSteps:               agent.EffectiveMaxSteps(opts.MaxSteps),
		MaxRetries:             effectiveMaxRetries(opts.MaxRetries),
		FromStage:              fromStage,
		Restart:                opts.Restart,
		Stages:                 WorkflowStages(WorkflowStageOptions{IncludeDeepDives: opts.IncludeDeepDives}),
		IncludeDeepDives:       opts.IncludeDeepDives,
		RenderExcalidraw:       opts.RenderExcalidraw,
		ExcalidrawImageOptions: opts.ExcalidrawImageOptions,
		AgentOutput:            boolValue(opts.AgentOutput, true),
		AccessPolicy:           accessPolicy,
		AgentContextScope:      contextScope,
		CodexOutput:            opts.CodexOutput,
		CleanOutput:            opts.CleanOutput,
	}, nil
}

func (p PlanResult) DryRunString() string {
	var b strings.Builder
	fmt.Fprintf(&b, "workspace: %s\n", p.Workspace)
	fmt.Fprintf(&b, "runner: %s\n", p.Runner)
	fmt.Fprintf(&b, "agent: %s\n", p.AgentName)
	fmt.Fprintf(&b, "model: %s\n", p.Model)
	if p.RepairModel == p.Model {
		fmt.Fprintf(&b, "repair_model: %s (defaults to model)\n", p.RepairModel)
	} else {
		fmt.Fprintf(&b, "repair_model: %s\n", p.RepairModel)
	}
	fmt.Fprintf(&b, "max_steps: %d\n", p.MaxSteps)
	fmt.Fprintf(&b, "max_retries: %d\n", p.MaxRetries)
	fmt.Fprintf(&b, "render_excalidraw: %t\n", p.RenderExcalidraw)
	fmt.Fprintf(&b, "agent_output: %t\n", p.AgentOutput)
	fmt.Fprintf(&b, "agent_permissions: %s\n", p.AccessPolicy.Profile)
	fmt.Fprintf(&b, "agent_read_scope: %s\n", p.AccessPolicy.ReadScope)
	fmt.Fprintf(&b, "agent_write_scope: %s\n", p.AccessPolicy.WriteScope)
	fmt.Fprintf(&b, "agent_context_scope: %s\n", p.AgentContextScope)
	fmt.Fprintf(&b, "agent_bash: %s\n", p.AccessPolicy.Bash)
	fmt.Fprintf(&b, "agent_web: %s\n", p.AccessPolicy.Web)
	if p.FromStage != "" {
		fmt.Fprintf(&b, "from_stage: %s\n", p.FromStage)
	}
	if p.Restart {
		b.WriteString("restart: true\n")
	}
	b.WriteString("stages:\n")
	for _, stage := range p.Stages {
		fmt.Fprintf(&b, "  - %s -> %s\n", stage.Name, stage.ArtifactPath)
		if len(stage.Dependencies) > 0 {
			fmt.Fprintf(&b, "    depends_on: %s\n", joinStageNames(stage.Dependencies))
		}
		if stage.AgentGenerated {
			if p.Runner == DirectRunnerName {
				fmt.Fprintf(&b, "    direct: OpenCode Go structured output (%s)\n", p.Model)
			} else {
				fmt.Fprintf(&b, "    agent: %s\n", p.CommandLine("<stage prompt>", p.Model))
			}
			if p.MaxRetries > 0 {
				if p.Runner == DirectRunnerName {
					fmt.Fprintf(&b, "    repair_direct: OpenCode Go structured output (%s)\n", p.RepairModel)
				} else {
					fmt.Fprintf(&b, "    repair_agent: %s\n", p.CommandLine("<repair prompt>", p.RepairModel))
				}
			}
		}
	}
	return b.String()
}

func effectiveRunner(value string) string {
	switch strings.TrimSpace(value) {
	case "", "agent":
		return "agent"
	case DirectRunnerName:
		return DirectRunnerName
	default:
		return strings.TrimSpace(value)
	}
}

func (p PlanResult) CommandLine(prompt string, model string) string {
	line, err := agent.CommandLine(context.Background(), p.AgentName, prompt, agent.RunOptions{
		Command:      p.AgentCommand,
		Model:        model,
		WorkDir:      p.Workspace,
		Quiet:        !p.AgentOutput,
		MaxSteps:     p.MaxSteps,
		ContextScope: p.AgentContextScope,
		AccessPolicy: p.AccessPolicy,
		CodexOutput:  p.CodexOutput,
		CleanOutput:  p.CleanOutput,
	})
	if err != nil {
		return err.Error()
	}
	return line
}

func RenderStagePrompt(stage StageDefinition, opts PromptOptions) (string, error) {
	if stage.PromptTemplate == "" {
		return "", fmt.Errorf("%s stage has no prompt template", stage.Name)
	}
	template, err := promptTemplates.ReadFile(filepath.Join("prompts", stage.PromptTemplate))
	if err != nil {
		return "", fmt.Errorf("reading prompt template %s: %w", stage.PromptTemplate, err)
	}

	context, err := priorContext(opts.Workspace, stage.Dependencies)
	if err != nil {
		return "", err
	}

	replacements := map[string]string{
		"ArtifactPath":          stage.ArtifactPath,
		"MaxSteps":              fmt.Sprint(agent.EffectiveMaxSteps(opts.MaxSteps)),
		"PriorContext":          context,
		"ReferenceContext":      referenceContextForStage(stage.Name, opts.UserPrompt),
		"UserPrompt":            strings.TrimSpace(opts.UserPrompt),
		"ValidationInstruction": validationInstruction(stage.ArtifactPath, opts.CanValidate),
	}
	return renderTemplate(helloInterviewPromptContext+"\n\n"+promptOperatingRules+"\n\nReference context:\n[% .ReferenceContext %]\n\n"+string(template), replacements), nil
}

func Slugify(prompt string) string {
	slug := strings.ToLower(strings.TrimSpace(prompt))
	slug = nonSlugChars.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return "design"
	}
	parts := strings.Split(slug, "-")
	if len(parts) <= 3 {
		return strings.Join(parts, "-")
	}
	return strings.Join(shortSlugWords(parts), "-") + "-" + shortSlugHash(slug)
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func shortSlugWords(parts []string) []string {
	words := make([]string, 0, 3)
	for _, part := range parts {
		if ignoredSlugWord(part) {
			continue
		}
		words = append(words, part)
		if len(words) == 3 {
			return words
		}
	}
	if len(words) > 0 {
		return words
	}
	if len(parts) < 3 {
		return parts
	}
	return parts[:3]
}

func ignoredSlugWord(word string) bool {
	switch word {
	case "a", "an", "and", "build", "create", "design", "designing", "for", "like", "of", "or", "the", "to", "with":
		return true
	default:
		return false
	}
}

func shortSlugHash(slug string) string {
	sum := sha256.Sum256([]byte(slug))
	return fmt.Sprintf("%x", sum[:4])
}

func effectiveMaxRetries(value int) int {
	if value < 0 {
		return 0
	}
	return value
}

func boolValue(value *bool, fallback bool) bool {
	if value != nil {
		return *value
	}
	return fallback
}

func effectivePlanAccessPolicy(policy agent.AccessPolicy) agent.AccessPolicy {
	if policy.Profile != "" {
		return policy
	}
	resolved, err := agent.ResolveAccessPolicy(agent.AccessPolicyOptions{})
	if err != nil {
		return agent.AccessPolicy{
			Profile:    agent.PermissionProfileRestricted,
			ReadScope:  agent.AccessScopeWorkspace,
			WriteScope: agent.AccessScopeArtifact,
			Bash:       agent.PermissionDeny,
			Web:        agent.PermissionDeny,
		}
	}
	return resolved
}

func validationInstruction(artifact string, canValidate bool) string {
	if !canValidate {
		return "Do not run shell commands for validation in this permission profile. Finish after writing the requested artifact; arc-agent will validate it after the agent run."
	}
	return fmt.Sprintf("After writing `%s`, run `arc-agent validate %s` from the workspace. If validation fails, fix the artifact and rerun validation until it passes.", artifact, artifact)
}

func parseFromStage(value string) (StageName, error) {
	if strings.TrimSpace(value) == "" {
		return "", nil
	}
	name := StageName(strings.TrimSpace(value))
	if !isResumeStage(name) {
		return "", fmt.Errorf("unknown stage %q (valid stages: %s)", value, strings.Join(validResumeStageNames(), ", "))
	}
	return name, nil
}

func isResumeStage(name StageName) bool {
	for _, stage := range DefaultStages() {
		if stage.Name == name && stage.AgentGenerated {
			return true
		}
	}
	return false
}

func validResumeStageNames() []string {
	stages := DefaultStages()
	names := make([]string, 0, len(stages))
	for _, stage := range stages {
		if stage.AgentGenerated {
			names = append(names, string(stage.Name))
		}
	}
	return names
}

func priorContext(workspace string, dependencies []StageName) (string, error) {
	if len(dependencies) == 0 {
		return "(none)", nil
	}

	var b strings.Builder
	for i, dependency := range dependencies {
		stage, ok := FindStage(dependency)
		if !ok {
			return "", fmt.Errorf("unknown dependency stage %q", dependency)
		}
		if i > 0 {
			b.WriteString("\n")
		}
		if err := appendArtifactContext(&b, workspace, stage.ArtifactPath); err != nil {
			return "", err
		}
	}
	return b.String(), nil
}

func appendArtifactContext(b *strings.Builder, workspace string, artifact string) error {
	path := filepath.Join(workspace, artifact)
	report, err := arcagent.ValidateFile(path)
	if err != nil {
		return fmt.Errorf("validating prior artifact %s: %w", path, err)
	}
	if !report.Valid() {
		return fmt.Errorf("prior artifact %s is invalid: %s", path, report.Error())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading prior artifact %s: %w", path, err)
	}
	fmt.Fprintf(b, "--- %s ---\n%s", artifact, strings.TrimRight(string(data), "\n"))
	b.WriteString("\n")
	return nil
}

func renderTemplate(template string, values map[string]string) string {
	out := template
	for key, value := range values {
		out = strings.ReplaceAll(out, "[% ."+key+" %]", value)
	}
	return out
}

func joinStageNames(stages []StageName) string {
	names := make([]string, 0, len(stages))
	for _, stage := range stages {
		names = append(names, string(stage))
	}
	return strings.Join(names, ", ")
}
