package arcagent

type DeepDivesArtifact struct {
	SchemaVersion string     `yaml:"schema_version"`
	DeepDives     []DeepDive `yaml:"deep_dives"`
	Review        Review     `yaml:"review"`
}

type DeepDive struct {
	ID          string   `yaml:"id"`
	Title       string   `yaml:"title"`
	Addresses   []string `yaml:"addresses"`
	Summary     string   `yaml:"summary"`
	Risks       []string `yaml:"risks"`
	Mitigations []string `yaml:"mitigations"`
}

type Review struct {
	Risks       []string `yaml:"risks"`
	Gaps        []string `yaml:"gaps"`
	Assumptions []string `yaml:"assumptions"`
}
