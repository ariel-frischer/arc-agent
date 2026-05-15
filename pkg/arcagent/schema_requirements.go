package arcagent

type RequirementsArtifact struct {
	SchemaVersion             string                     `yaml:"schema_version" json:"schema_version"`
	Problem                   string                     `yaml:"problem" json:"problem"`
	FunctionalRequirements    []FunctionalRequirement    `yaml:"functional_requirements" json:"functional_requirements"`
	NonFunctionalRequirements []NonFunctionalRequirement `yaml:"non_functional_requirements" json:"non_functional_requirements"`
	CAPChoice                 CAPChoice                  `yaml:"cap_choice" json:"cap_choice"`
	LatencyTargets            []LatencyTarget            `yaml:"latency_targets" json:"latency_targets"`
	Throughput                string                     `yaml:"throughput" json:"throughput"`
	Scalability               string                     `yaml:"scalability" json:"scalability"`
	Durability                string                     `yaml:"durability" json:"durability"`
	OutOfScope                []string                   `yaml:"out_of_scope" json:"out_of_scope"`
	Assumptions               []string                   `yaml:"assumptions" json:"assumptions"`
}

type FunctionalRequirement struct {
	ID          string `yaml:"id" json:"id"`
	Description string `yaml:"description" json:"description"`
}

type NonFunctionalRequirement struct {
	ID               string `yaml:"id" json:"id"`
	Category         string `yaml:"category" json:"category"`
	Description      string `yaml:"description" json:"description"`
	MeasurableTarget string `yaml:"measurable_target" json:"measurable_target"`
}

type CAPChoice struct {
	Choice    string `yaml:"choice" json:"choice"`
	Rationale string `yaml:"rationale" json:"rationale"`
}

type LatencyTarget struct {
	Operation string `yaml:"operation" json:"operation"`
	Target    string `yaml:"target" json:"target"`
}
