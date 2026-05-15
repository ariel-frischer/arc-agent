package arcagent

type HighLevelDesignArtifact struct {
	SchemaVersion       string                `yaml:"schema_version" json:"schema_version"`
	Components          []Component           `yaml:"components" json:"components"`
	DataStores          []DataStore           `yaml:"data_stores" json:"data_stores"`
	RequestFlows        []RequestFlow         `yaml:"request_flows" json:"request_flows"`
	SolutionProgression []RequirementSolution `yaml:"solution_progression" json:"solution_progression"`
	Summary             string                `yaml:"summary" json:"summary"`
	KeyDecisions        []KeyDecision         `yaml:"key_decisions" json:"key_decisions"`
}

type Component struct {
	Name                string   `yaml:"name" json:"name"`
	Description         string   `yaml:"description" json:"description"`
	Responsibilities    []string `yaml:"responsibilities" json:"responsibilities"`
	Rationale           string   `yaml:"rationale" json:"rationale"`
	OperationalConcerns []string `yaml:"operational_concerns" json:"operational_concerns"`
}

type DataStore struct {
	Name        string `yaml:"name" json:"name"`
	Type        string `yaml:"type" json:"type"`
	Description string `yaml:"description" json:"description"`
}

type RequestFlow struct {
	Name  string   `yaml:"name" json:"name"`
	Steps []string `yaml:"steps" json:"steps"`
}

type RequirementSolution struct {
	RequirementID string       `yaml:"requirement_id" json:"requirement_id"`
	Bad           SolutionTier `yaml:"bad" json:"bad"`
	Good          SolutionTier `yaml:"good" json:"good"`
	Great         SolutionTier `yaml:"great" json:"great"`
}

type SolutionTier struct {
	Summary   string   `yaml:"summary" json:"summary"`
	Tradeoffs []string `yaml:"tradeoffs" json:"tradeoffs"`
}

type KeyDecision struct {
	Decision  string   `yaml:"decision" json:"decision"`
	Rationale string   `yaml:"rationale" json:"rationale"`
	Tradeoffs []string `yaml:"tradeoffs" json:"tradeoffs"`
}
