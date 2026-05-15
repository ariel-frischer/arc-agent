package arcagent

import "time"

type Manifest struct {
	Prompt      string          `yaml:"prompt"`
	Slug        string          `yaml:"slug"`
	Created     time.Time       `yaml:"created"`
	ToolVersion string          `yaml:"tool_version"`
	Agent       AgentSettings   `yaml:"agent"`
	Stages      []ManifestStage `yaml:"stages"`
}

type AgentSettings struct {
	Preset   string `yaml:"preset"`
	Name     string `yaml:"name,omitempty"`
	Command  string `yaml:"command,omitempty"`
	Model    string `yaml:"model"`
	MaxSteps int    `yaml:"max_steps"`
}

type ManifestStage struct {
	Name             string            `yaml:"name"`
	Status           string            `yaml:"status"`
	Artifact         string            `yaml:"artifact"`
	Dependencies     []string          `yaml:"dependencies,omitempty"`
	ValidationResult *ValidationResult `yaml:"validation_result,omitempty"`
}

type ValidationResult struct {
	Status   string `yaml:"status"`
	Artifact string `yaml:"artifact,omitempty"`
	Rule     string `yaml:"rule,omitempty"`
	Message  string `yaml:"message,omitempty"`
	Path     string `yaml:"path,omitempty"`
	Field    string `yaml:"field,omitempty"`
	Expected string `yaml:"expected,omitempty"`
	Hint     string `yaml:"hint,omitempty"`
}
