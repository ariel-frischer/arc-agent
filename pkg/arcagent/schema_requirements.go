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

type EntitiesArtifact struct {
	SchemaVersion string   `yaml:"schema_version"`
	Entities      []Entity `yaml:"entities"`
}

type Entity struct {
	Name        string        `yaml:"name"`
	Description string        `yaml:"description"`
	IDField     string        `yaml:"id_field"`
	Fields      []EntityField `yaml:"fields"`
}

type EntityField struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Description string `yaml:"description"`
}

type APIArtifact struct {
	SchemaVersion  string          `yaml:"schema_version"`
	InterfaceStyle string          `yaml:"interface_style"`
	Groups         []EndpointGroup `yaml:"endpoint_groups"`
}

type EndpointGroup struct {
	Name           string     `yaml:"name"`
	RequirementIDs []string   `yaml:"requirement_ids"`
	Endpoints      []Endpoint `yaml:"endpoints"`
}

type Endpoint struct {
	Method      string       `yaml:"method"`
	Path        string       `yaml:"path"`
	Description string       `yaml:"description"`
	Request     string       `yaml:"request,omitempty"`
	Response    string       `yaml:"response"`
	StatusCodes []int        `yaml:"status_codes"`
	Pagination  string       `yaml:"pagination,omitempty"`
	Async       *AsyncStatus `yaml:"async,omitempty"`
}

type AsyncStatus struct {
	AcceptedStatus int    `yaml:"accepted_status"`
	StatusPath     string `yaml:"status_path"`
}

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
