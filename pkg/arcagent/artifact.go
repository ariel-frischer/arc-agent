package arcagent

import "path/filepath"

// ArtifactType identifies one source or rendered artifact in a design workspace.
type ArtifactType string

const (
	ArtifactManifest        ArtifactType = "manifest"
	ArtifactRequirements    ArtifactType = "requirements"
	ArtifactEntities        ArtifactType = "entities"
	ArtifactAPI             ArtifactType = "api"
	ArtifactHighLevelDesign ArtifactType = "high_level_design"
	ArtifactDeepDives       ArtifactType = "deep_dives"
	ArtifactDiagram         ArtifactType = "diagram"
	ArtifactMarkdown        ArtifactType = "markdown"
	ArtifactMermaid         ArtifactType = "mermaid"
	ArtifactPNG             ArtifactType = "png"
	ArtifactSVG             ArtifactType = "svg"
	ArtifactExcalidraw      ArtifactType = "excalidraw"
	ArtifactExcalidrawPNG   ArtifactType = "excalidraw_png"
	ArtifactExcalidrawSVG   ArtifactType = "excalidraw_svg"
)

const (
	ManifestFilename        = "arc.yaml"
	RequirementsFilename    = "01-requirements.yaml"
	EntitiesFilename        = "02-entities.yaml"
	APIFilename             = "03-api.yaml"
	HighLevelDesignFilename = "04-high-level-design.yaml"
	DeepDivesFilename       = "05-deep-dives.yaml"
	DiagramFilename         = "06-diagram.yaml"
	MarkdownFilename        = "DESIGN.md"
	MermaidFilename         = "diagram.mmd"
	PNGFilename             = "diagram.png"
	SVGFilename             = "diagram.svg"
	ExcalidrawFilename      = "diagram.excalidraw"
	ExcalidrawPNGFilename   = "diagram.excalidraw.png"
	ExcalidrawSVGFilename   = "diagram.excalidraw.svg"
)

// ArtifactSpec records the expected workspace filename for an artifact type.
type ArtifactSpec struct {
	Type     ArtifactType
	Filename string
	Source   bool
}

// MVPArtifacts lists the complete MVP workspace contract in render order.
var MVPArtifacts = []ArtifactSpec{
	{Type: ArtifactManifest, Filename: ManifestFilename, Source: true},
	{Type: ArtifactRequirements, Filename: RequirementsFilename, Source: true},
	{Type: ArtifactEntities, Filename: EntitiesFilename, Source: true},
	{Type: ArtifactAPI, Filename: APIFilename, Source: true},
	{Type: ArtifactHighLevelDesign, Filename: HighLevelDesignFilename, Source: true},
	{Type: ArtifactDeepDives, Filename: DeepDivesFilename, Source: true},
	{Type: ArtifactDiagram, Filename: DiagramFilename, Source: true},
	{Type: ArtifactMermaid, Filename: MermaidFilename},
	{Type: ArtifactMarkdown, Filename: MarkdownFilename},
	{Type: ArtifactSVG, Filename: SVGFilename},
	{Type: ArtifactPNG, Filename: PNGFilename},
	{Type: ArtifactExcalidraw, Filename: ExcalidrawFilename},
	{Type: ArtifactExcalidrawSVG, Filename: ExcalidrawSVGFilename},
	{Type: ArtifactExcalidrawPNG, Filename: ExcalidrawPNGFilename},
}

// SourceArtifacts lists YAML artifacts that are validated before rendering.
var SourceArtifacts = []ArtifactSpec{
	MVPArtifacts[0],
	MVPArtifacts[1],
	MVPArtifacts[2],
	MVPArtifacts[3],
	MVPArtifacts[4],
	MVPArtifacts[5],
	MVPArtifacts[6],
}

// WorkspacePaths exposes canonical artifact paths for one design workspace.
type WorkspacePaths struct {
	Root string
}

func (p WorkspacePaths) Manifest() string {
	return filepath.Join(p.Root, ManifestFilename)
}

func (p WorkspacePaths) Requirements() string {
	return filepath.Join(p.Root, RequirementsFilename)
}

func (p WorkspacePaths) Entities() string {
	return filepath.Join(p.Root, EntitiesFilename)
}

func (p WorkspacePaths) API() string {
	return filepath.Join(p.Root, APIFilename)
}

func (p WorkspacePaths) HighLevelDesign() string {
	return filepath.Join(p.Root, HighLevelDesignFilename)
}

func (p WorkspacePaths) DeepDives() string {
	return filepath.Join(p.Root, DeepDivesFilename)
}

func (p WorkspacePaths) Diagram() string {
	return filepath.Join(p.Root, DiagramFilename)
}

func (p WorkspacePaths) Mermaid() string {
	return filepath.Join(p.Root, MermaidFilename)
}

func (p WorkspacePaths) Markdown() string {
	return filepath.Join(p.Root, MarkdownFilename)
}

func (p WorkspacePaths) PNG() string {
	return filepath.Join(p.Root, PNGFilename)
}

func (p WorkspacePaths) SVG() string {
	return filepath.Join(p.Root, SVGFilename)
}

func (p WorkspacePaths) Excalidraw() string {
	return filepath.Join(p.Root, ExcalidrawFilename)
}

func (p WorkspacePaths) ExcalidrawPNG() string {
	return filepath.Join(p.Root, ExcalidrawPNGFilename)
}

func (p WorkspacePaths) ExcalidrawSVG() string {
	return filepath.Join(p.Root, ExcalidrawSVGFilename)
}
