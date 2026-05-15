package arcagent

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
