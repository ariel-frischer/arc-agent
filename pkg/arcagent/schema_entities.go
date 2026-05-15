package arcagent

type EntitiesArtifact struct {
	SchemaVersion string   `yaml:"schema_version" json:"schema_version"`
	Entities      []Entity `yaml:"entities" json:"entities"`
}

type Entity struct {
	Name        string        `yaml:"name" json:"name"`
	Description string        `yaml:"description" json:"description"`
	IDField     string        `yaml:"id_field" json:"id_field"`
	Fields      []EntityField `yaml:"fields" json:"fields"`
}

type EntityField struct {
	Name        string `yaml:"name" json:"name"`
	Type        string `yaml:"type" json:"type"`
	Description string `yaml:"description" json:"description"`
}
