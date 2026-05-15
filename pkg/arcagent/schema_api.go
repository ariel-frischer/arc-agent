package arcagent

type APIArtifact struct {
	SchemaVersion  string          `yaml:"schema_version" json:"schema_version"`
	InterfaceStyle string          `yaml:"interface_style" json:"interface_style"`
	Groups         []EndpointGroup `yaml:"endpoint_groups" json:"endpoint_groups"`
}

type EndpointGroup struct {
	Name           string     `yaml:"name" json:"name"`
	RequirementIDs []string   `yaml:"requirement_ids" json:"requirement_ids"`
	Endpoints      []Endpoint `yaml:"endpoints" json:"endpoints"`
}

type Endpoint struct {
	Method      string       `yaml:"method" json:"method"`
	Path        string       `yaml:"path" json:"path"`
	Description string       `yaml:"description" json:"description"`
	Request     string       `yaml:"request,omitempty" json:"request,omitempty"`
	Response    string       `yaml:"response" json:"response"`
	StatusCodes []int        `yaml:"status_codes" json:"status_codes"`
	Pagination  string       `yaml:"pagination,omitempty" json:"pagination,omitempty"`
	Async       *AsyncStatus `yaml:"async,omitempty" json:"async,omitempty"`
}

type AsyncStatus struct {
	AcceptedStatus int    `yaml:"accepted_status" json:"accepted_status"`
	StatusPath     string `yaml:"status_path" json:"status_path"`
}
