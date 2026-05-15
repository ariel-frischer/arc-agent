package arcagent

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
