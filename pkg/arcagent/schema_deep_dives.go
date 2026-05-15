package arcagent

type DeepDivesArtifact struct {
	SchemaVersion string     `yaml:"schema_version" json:"schema_version"`
	DeepDives     []DeepDive `yaml:"deep_dives" json:"deep_dives"`
	Review        Review     `yaml:"review" json:"review"`
}

type DeepDive struct {
	ID          string   `yaml:"id" json:"id"`
	Title       string   `yaml:"title" json:"title"`
	Addresses   []string `yaml:"addresses" json:"addresses"`
	Summary     string   `yaml:"summary" json:"summary"`
	Risks       []string `yaml:"risks" json:"risks"`
	Mitigations []string `yaml:"mitigations" json:"mitigations"`
}

type Review struct {
	Risks       []string `yaml:"risks" json:"risks"`
	Gaps        []string `yaml:"gaps" json:"gaps"`
	Assumptions []string `yaml:"assumptions" json:"assumptions"`
}
