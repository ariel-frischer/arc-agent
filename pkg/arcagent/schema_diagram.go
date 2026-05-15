package arcagent

type DiagramArtifact struct {
	SchemaVersion        string   `yaml:"schema_version" json:"schema_version"`
	Title                string   `yaml:"title" json:"title"`
	Intent               Intent   `yaml:"intent" json:"intent"`
	Description          string   `yaml:"description" json:"description"`
	Mermaid              string   `yaml:"mermaid" json:"mermaid"`
	ReferencedComponents []string `yaml:"referenced_components" json:"referenced_components"`
	Notes                []string `yaml:"notes,omitempty" json:"notes,omitempty"`
}

type Intent struct {
	Purpose     string   `yaml:"purpose" json:"purpose"`
	Constraints []string `yaml:"constraints" json:"constraints"`
}
