package arcagent

type HighLevelDesignArtifact struct {
	SchemaVersion       string                `yaml:"schema_version"`
	Components          []Component           `yaml:"components"`
	DataStores          []DataStore           `yaml:"data_stores"`
	RequestFlows        []RequestFlow         `yaml:"request_flows"`
	SolutionProgression []RequirementSolution `yaml:"solution_progression"`
	Summary             string                `yaml:"summary"`
	KeyDecisions        []KeyDecision         `yaml:"key_decisions"`
}

type Component struct {
	Name                string   `yaml:"name"`
	Description         string   `yaml:"description"`
	Responsibilities    []string `yaml:"responsibilities"`
	Rationale           string   `yaml:"rationale"`
	OperationalConcerns []string `yaml:"operational_concerns"`
}

type DataStore struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Description string `yaml:"description"`
}

type RequestFlow struct {
	Name  string   `yaml:"name"`
	Steps []string `yaml:"steps"`
}

type RequirementSolution struct {
	RequirementID string       `yaml:"requirement_id"`
	Bad           SolutionTier `yaml:"bad"`
	Good          SolutionTier `yaml:"good"`
	Great         SolutionTier `yaml:"great"`
}

type SolutionTier struct {
	Summary   string   `yaml:"summary"`
	Tradeoffs []string `yaml:"tradeoffs"`
}

type KeyDecision struct {
	Decision  string   `yaml:"decision"`
	Rationale string   `yaml:"rationale"`
	Tradeoffs []string `yaml:"tradeoffs"`
}
