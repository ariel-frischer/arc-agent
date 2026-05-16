package arcagent

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderMarkdownUsesHelloInterviewSectionOrder(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))

	if err := RenderMarkdown(dir); err != nil {
		t.Fatalf("rendering markdown: %v", err)
	}

	document := readFile(t, filepath.Join(dir, MarkdownFilename))
	assertSectionOrder(t, document, []string{
		"## Understanding the Problem",
		"## Functional Requirements",
		"## Non-Functional Requirements",
		"## Out of Scope",
		"## Core Entities",
		"## API or System Interface",
		"## High-Level Design",
		"## Mermaid Diagram",
		"## Potential Deep Dives",
		"## Design Review",
		"## Key Decisions",
	})
}

func TestRenderMarkdownIsByteIdenticalForUnchangedInputs(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))

	if err := RenderMarkdown(dir); err != nil {
		t.Fatalf("first render: %v", err)
	}
	first := readFile(t, filepath.Join(dir, MarkdownFilename))

	if err := RenderMarkdown(dir); err != nil {
		t.Fatalf("second render: %v", err)
	}
	second := readFile(t, filepath.Join(dir, MarkdownFilename))

	if first != second {
		t.Fatal("markdown output changed between unchanged renders")
	}
}

func TestRenderMarkdownSeparatesSectionsWithBlankLines(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))

	if err := RenderMarkdown(dir); err != nil {
		t.Fatalf("rendering markdown: %v", err)
	}

	document := readFile(t, filepath.Join(dir, MarkdownFilename))
	lines := strings.Split(document, "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, "## ") || i == 0 {
			continue
		}
		if strings.TrimSpace(lines[i-1]) != "" {
			t.Fatalf("section %q is not preceded by a blank line", line)
		}
	}
}

func TestRenderMermaidWritesCanonicalDiagramBlock(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))

	if err := RenderMermaid(dir); err != nil {
		t.Fatalf("rendering mermaid: %v", err)
	}

	got := readFile(t, filepath.Join(dir, MermaidFilename))
	want := "---\n" +
		"title: \"URL Shortener Architecture\"\n" +
		"---\n" +
		"%%{init: {\"htmlLabels\": false, \"flowchart\": {\"htmlLabels\": false}}}%%\n" +
		"flowchart LR\n" +
		"  User[User] -->|1 Create link| LinkAPI[Link API]\n" +
		"  LinkAPI --> LinkStore[(Link Store)]\n" +
		"  Visitor[Visitor] -->|2 Resolve short URL| RedirectService[Redirect Service]\n" +
		"  RedirectService --> RedirectCache[(Redirect Cache)]\n" +
		"  RedirectService --> LinkStore\n" +
		"  RedirectService -->|async click event| ClickQueue[Click Event Queue]\n" +
		"  ClickQueue --> AnalyticsWorker[Analytics Worker]\n" +
		"  AnalyticsWorker --> AnalyticsStore[(Analytics Store)]\n"
	if got != want {
		t.Fatalf("mermaid output mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}

func TestParseSVGViewBoxDimensions(t *testing.T) {
	size, ok, err := parseSVGViewBoxDimensions(`<svg width="100%" viewBox="0 -49 2580.0078125 537.3776245"></svg>`)
	if err != nil {
		t.Fatalf("parsing dimensions: %v", err)
	}
	if !ok {
		t.Fatal("expected viewBox dimensions")
	}
	if size.Width != 2580.0078125 || size.Height != 537.3776245 {
		t.Fatalf("dimensions = %+v", size)
	}
}

func TestRenderExcalidrawWritesEditableScene(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))

	if err := RenderExcalidraw(dir); err != nil {
		t.Fatalf("rendering excalidraw: %v", err)
	}

	got := readFile(t, filepath.Join(dir, ExcalidrawFilename))
	assertContains(t, got, `"type": "excalidraw"`)
	assertContains(t, got, `"source": "arc-agent"`)
	assertContains(t, got, `"text": "Link API"`)
	assertContains(t, got, `"text": "1 Create link"`)
	assertContains(t, got, `"endArrowhead": "arrow"`)
}

func TestRenderExcalidrawSupportsStandaloneNodeDeclarations(t *testing.T) {
	item := DiagramArtifact{
		Title: "Standalone Nodes",
		Mermaid: "flowchart LR\n" +
			"  Rider[Rider]\n" +
			"  TripDB[(Trip Database)]\n" +
			"  Rider --> TripDB\n",
	}

	got, err := renderExcalidraw(item, ExcalidrawRenderOptions{})
	if err != nil {
		t.Fatalf("rendering excalidraw: %v", err)
	}

	document := string(got)
	assertContains(t, document, `"text": "Rider"`)
	assertContains(t, document, `"text": "Trip Database"`)
	assertContains(t, document, `"endArrowhead": "arrow"`)
}

func TestRenderExcalidrawSupportsDarkTheme(t *testing.T) {
	item := DiagramArtifact{
		Title:   "Dark Theme",
		Mermaid: "flowchart LR\n  A[API] --> B[(Database)]\n",
	}

	got, err := renderExcalidraw(item, ExcalidrawRenderOptions{Theme: "dark"})
	if err != nil {
		t.Fatalf("rendering excalidraw: %v", err)
	}

	document := string(got)
	assertContains(t, document, `"theme": "dark"`)
	assertContains(t, document, `"viewBackgroundColor": "#1e1e2e"`)
	assertContains(t, document, `"strokeColor": "#e5e5e5"`)
}

func TestRenderExcalidrawKeepsCyclicGraphsCompact(t *testing.T) {
	item := DiagramArtifact{
		Title: "Ride-Hailing Dispatch Architecture",
		Mermaid: "flowchart LR\n" +
			"  Rider[Rider Client] -->|1 Request trip| TripAPI[Trip Request API]\n" +
			"  TripAPI -->|2 Offer| Driver[Driver Client]\n" +
			"  Driver -->|3 Accept trip| TripAPI\n" +
			"  TripAPI --> MatchQueue[Matching Queue]\n" +
			"  MatchQueue --> MatchingSvc[Matching Service]\n" +
			"  MatchingSvc --> DriverIndex[(Driver Location Index)]\n" +
			"  MatchingSvc --> TripStore[(Trip Store)]\n" +
			"  TripStore --> Rider\n",
	}

	got, err := renderExcalidraw(item, ExcalidrawRenderOptions{})
	if err != nil {
		t.Fatalf("rendering excalidraw: %v", err)
	}
	scene := parseExcalidrawScene(t, got)
	bounds := excalidrawElementsBounds(scene.Elements)
	if bounds.width() > 1800 {
		t.Fatalf("cyclic graph rendered too wide: bounds=%+v", bounds)
	}
	title := findExcalidrawElement(t, scene.Elements, "title")
	titleCenter := elementFloat(title, "x") + elementFloat(title, "width")/2
	graphCenter := graphElementCenter(scene.Elements)
	if absFloat(titleCenter-graphCenter) > 2 {
		t.Fatalf("title is not centered over graph: titleCenter=%f graphCenter=%f", titleCenter, graphCenter)
	}
}

func TestRenderExcalidrawCollapsesRepeatedDirectedEdges(t *testing.T) {
	item := DiagramArtifact{
		Title: "Repeated Directed Edges",
		Mermaid: "flowchart LR\n" +
			"  Client[Client] -->|create| API[API]\n" +
			"  Client -->|read| API\n" +
			"  Client -->|update| API\n" +
			"  API -->|invalidate| Client\n" +
			"  API --> Store[(Store)]\n" +
			"  API --> Cache[(Cache)]\n",
	}

	got, err := renderExcalidraw(item, ExcalidrawRenderOptions{})
	if err != nil {
		t.Fatalf("rendering excalidraw: %v", err)
	}

	scene := parseExcalidrawScene(t, got)
	var arrows []excalidrawElement
	for _, element := range scene.Elements {
		id, _ := element["id"].(string)
		if strings.HasPrefix(id, "arrow_") {
			arrows = append(arrows, element)
		}
	}

	if len(arrows) != 4 {
		t.Fatalf("expected repeated Client->API edges to collapse to 4 arrows total, got %d", len(arrows))
	}
	assertContains(t, string(got), `"text": "create / read / update"`)
	assertContains(t, string(got), `"text": "invalidate"`)
}

func TestRenderExcalidrawSVGLayoutCollapsesRepeatedDirectedEdges(t *testing.T) {
	item := DiagramArtifact{
		Title: "Repeated SVG Edges",
		Mermaid: "flowchart LR\n" +
			"  A[Client] -->|create| B[API]\n" +
			"  A -->|read| B\n",
	}
	layout := svgLayout{
		nodes: []svgLayoutNode{
			{id: "A", text: "Client", shape: "rectangle", x: 0, y: 0, width: 100, height: 50},
			{id: "B", text: "API", shape: "rectangle", x: 200, y: 0, width: 100, height: 50},
		},
		edges: []svgLayoutEdge{
			{id: "L_A_B_0", points: []excalidrawPoint{{x: 100, y: 25}, {x: 200, y: 25}}, label: svgLayoutLabel{text: "create", x: 150, y: 10}},
			{id: "L_A_B_1", points: []excalidrawPoint{{x: 100, y: 35}, {x: 200, y: 35}}, label: svgLayoutLabel{text: "read", x: 150, y: 35}},
		},
	}
	graph, err := parseArcMermaid(item.Mermaid)
	if err != nil {
		t.Fatalf("parsing Mermaid: %v", err)
	}

	elements := renderExcalidrawSVGLayoutElements(item, graph, layout, normalizeExcalidrawTheme("dark"))

	var arrows []excalidrawElement
	for _, element := range elements {
		id, _ := element["id"].(string)
		if strings.HasPrefix(id, "arrow_") {
			arrows = append(arrows, element)
		}
	}
	if len(arrows) != 1 {
		t.Fatalf("expected repeated SVG edges to collapse to 1 arrow, got %d", len(arrows))
	}
	label := findExcalidrawElement(t, elements, "edge_label_L_A_B_0")
	if label["text"] != "create / read" {
		t.Fatalf("collapsed label = %q, want create / read", label["text"])
	}
}

func TestRenderExcalidrawUsesMermaidSVGLayoutWhenAvailable(t *testing.T) {
	requireExternalMermaidTest(t)
	if _, err := exec.LookPath("mmdc"); err != nil {
		t.Skip("mmdc not installed")
	}
	mermaid := readOptionalMermaidFixture(t, filepath.Join("..", "..", "designs", "bitly", MermaidFilename))

	got, err := renderExcalidraw(DiagramArtifact{
		Title:   "Bitly",
		Mermaid: mermaid,
	}, ExcalidrawRenderOptions{})
	if err != nil {
		t.Fatalf("rendering excalidraw: %v", err)
	}

	scene := parseExcalidrawScene(t, got)
	redirect := findExcalidrawElement(t, scene.Elements, "RedirectService")
	if elementFloat(redirect, "x") > 1300 {
		t.Fatalf("expected Mermaid SVG layout coordinates, RedirectService x=%f", elementFloat(redirect, "x"))
	}
	arrow := findExcalidrawElement(t, scene.Elements, "arrow_L_RedirectCache_URLDB_0")
	points, _ := arrow["points"].([]any)
	if len(points) < 5 {
		t.Fatalf("expected Mermaid reflection points, got %d", len(points))
	}
}

func TestRenderExcalidrawPreservesMermaidQueueShapesFromSVGLayout(t *testing.T) {
	requireExternalMermaidTest(t)
	if _, err := exec.LookPath("mmdc"); err != nil {
		t.Skip("mmdc not installed")
	}
	mermaid := readOptionalMermaidFixture(t, filepath.Join("..", "..", "designs", "notifications", MermaidFilename))

	got, err := renderExcalidraw(DiagramArtifact{
		Title:   "Notification Delivery Architecture",
		Mermaid: mermaid,
	}, ExcalidrawRenderOptions{})
	if err != nil {
		t.Fatalf("rendering excalidraw: %v", err)
	}

	scene := parseExcalidrawScene(t, got)
	for _, id := range []string{"FanoutQ", "EmailQ", "PushQ", "SMSQ", "DLQ"} {
		element := findExcalidrawElement(t, scene.Elements, id)
		if elementFloat(element, "width") <= 0 || elementFloat(element, "height") <= 0 {
			t.Fatalf("queue node %q has invalid bounds: %+v", id, element)
		}
	}
}

func TestParseMermaidSVGLayoutSupportsGroupedPathNodeContainers(t *testing.T) {
	layout, err := parseMermaidSVGLayout([]byte(`<svg>
<g class="node default queue" id="my-svg-flowchart-FanoutQ-1" transform="translate(100, 200)">
  <g class="basic label-container outer-path" transform="translate(4,0)">
    <path d="M-61.8 -16 C-59 -12, -57 -8, -53.8 0 C-55 4, -58 8, -61.8 16 C-34 16, -6 16, 53.8 16 C53.8 4, 53.8 -6, 53.8 -16 C15 -16, -22 -16, -61.8 -16"/>
  </g>
  <g class="label"><text><tspan>Fanout</tspan><tspan> Queue</tspan></text></g>
</g>
<path data-edge="true" data-id="L_A_B_0" data-points="W3sieCI6MCwieSI6MH0seyJ4IjoxLCJ5IjoxfV0="/>
</svg>`))
	if err != nil {
		t.Fatalf("parsing SVG layout: %v", err)
	}

	node := svgLayoutNode{}
	for _, candidate := range layout.nodes {
		if candidate.id == "FanoutQ" {
			node = candidate
			break
		}
	}
	if node.id == "" {
		t.Fatalf("FanoutQ missing from layout: %+v", layout.nodes)
	}
	if node.width <= 0 || node.height <= 0 {
		t.Fatalf("FanoutQ has invalid bounds: %+v", node)
	}
	if node.text != "Fanout Queue" {
		t.Fatalf("FanoutQ text = %q, want Fanout Queue", node.text)
	}
}

func readOptionalMermaidFixture(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		t.Skipf("optional Mermaid fixture not found: %s", path)
	}
	if err != nil {
		t.Fatalf("reading Mermaid fixture: %v", err)
	}
	return string(data)
}

func TestRenderMarkdownAddsDiagramTitleAndDescription(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))

	if err := RenderMarkdown(dir); err != nil {
		t.Fatalf("rendering markdown: %v", err)
	}

	document := readFile(t, filepath.Join(dir, MarkdownFilename))
	assertContains(t, document, `<h3 align="center">URL Shortener Architecture</h3>`)
	assertContains(t, document, `<p align="center"><sub>Shows link creation, redirect resolution, cache fallback, and asynchronous analytics.</sub></p>`)
}

func TestRenderRefusesInvalidWorkspaceWithoutWritingOutput(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	if err := os.Remove(filepath.Join(dir, EntitiesFilename)); err != nil {
		t.Fatalf("removing entity artifact: %v", err)
	}

	err := RenderMarkdown(dir)
	if err == nil {
		t.Fatal("expected invalid workspace error")
	}
	if !strings.Contains(err.Error(), EntitiesFilename) {
		t.Fatalf("error %q missing invalid artifact", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, MarkdownFilename)); !os.IsNotExist(statErr) {
		t.Fatalf("markdown output was written for invalid workspace: %v", statErr)
	}
}

func assertSectionOrder(t *testing.T, document string, sections []string) {
	t.Helper()

	previous := -1
	for _, section := range sections {
		index := strings.Index(document, section)
		if index == -1 {
			t.Fatalf("document missing section %q:\n%s", section, document)
		}
		if index <= previous {
			t.Fatalf("section %q appears out of order", section)
		}
		previous = index
	}
}

func assertContains(t *testing.T, document string, want string) {
	t.Helper()

	if !strings.Contains(document, want) {
		t.Fatalf("document missing %q:\n%s", want, document)
	}
}

func parseExcalidrawScene(t *testing.T, data []byte) excalidrawScene {
	t.Helper()

	var scene excalidrawScene
	if err := json.Unmarshal(data, &scene); err != nil {
		t.Fatalf("parsing excalidraw scene: %v", err)
	}
	return scene
}

func findExcalidrawElement(t *testing.T, elements []excalidrawElement, id string) excalidrawElement {
	t.Helper()

	for _, element := range elements {
		if element["id"] == id {
			return element
		}
	}
	t.Fatalf("element %q not found", id)
	return nil
}

func graphElementCenter(elements []excalidrawElement) float64 {
	var graphElements []excalidrawElement
	for _, element := range elements {
		if element["id"] == "title" {
			continue
		}
		graphElements = append(graphElements, element)
	}
	bounds := excalidrawElementsBounds(graphElements)
	return bounds.minX + bounds.width()/2
}

func assertDistinctFloatValues(t *testing.T, values []float64, minimumGap float64) {
	t.Helper()

	for i, value := range values {
		for _, other := range values[i+1:] {
			if absFloat(value-other) < minimumGap {
				t.Fatalf("values are too close: %v", values)
			}
		}
	}
}

func requireExternalMermaidTest(t *testing.T) {
	t.Helper()

	if os.Getenv("ARC_AGENT_EXTERNAL_TESTS") != "1" {
		t.Skip("set ARC_AGENT_EXTERNAL_TESTS=1 to run tests that invoke real mmdc")
	}
}
