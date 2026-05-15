package arcagent

type DiagramArtifact struct {
	SchemaVersion        string   `yaml:"schema_version"`
	Title                string   `yaml:"title"`
	Intent               Intent   `yaml:"intent"`
	Description          string   `yaml:"description"`
	Mermaid              string   `yaml:"mermaid"`
	ReferencedComponents []string `yaml:"referenced_components"`
	Notes                []string `yaml:"notes,omitempty"`
}

type Intent struct {
	Purpose     string   `yaml:"purpose"`
	Constraints []string `yaml:"constraints"`
}
