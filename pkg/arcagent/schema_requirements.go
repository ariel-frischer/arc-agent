package arcagent

type RequirementsArtifact struct {
	SchemaVersion             string                     `yaml:"schema_version"`
	Problem                   string                     `yaml:"problem"`
	FunctionalRequirements    []FunctionalRequirement    `yaml:"functional_requirements"`
	NonFunctionalRequirements []NonFunctionalRequirement `yaml:"non_functional_requirements"`
	CAPChoice                 CAPChoice                  `yaml:"cap_choice"`
	LatencyTargets            []LatencyTarget            `yaml:"latency_targets"`
	Throughput                string                     `yaml:"throughput"`
	Scalability               string                     `yaml:"scalability"`
	Durability                string                     `yaml:"durability"`
	OutOfScope                []string                   `yaml:"out_of_scope"`
	Assumptions               []string                   `yaml:"assumptions"`
}

type FunctionalRequirement struct {
	ID          string `yaml:"id"`
	Description string `yaml:"description"`
}

type NonFunctionalRequirement struct {
	ID               string `yaml:"id"`
	Category         string `yaml:"category"`
	Description      string `yaml:"description"`
	MeasurableTarget string `yaml:"measurable_target"`
}

type CAPChoice struct {
	Choice    string `yaml:"choice"`
	Rationale string `yaml:"rationale"`
}

type LatencyTarget struct {
	Operation string `yaml:"operation"`
	Target    string `yaml:"target"`
}
