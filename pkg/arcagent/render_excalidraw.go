package arcagent

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	excalidrawNodeWidth  = 190.0
	excalidrawNodeHeight = 72.0
	excalidrawXGap       = 90.0
	excalidrawYGap       = 52.0
)

var mermaidEdgePattern = regexp.MustCompile(`^\s*(.+?)\s*(-->|-.->|<->)\s*(?:\|([^|]+)\|\s*)?(.+?)\s*$`)

// RenderExcalidraw validates a workspace and writes an editable Excalidraw scene.
func RenderExcalidraw(workspacePath string) error {
	workspace, err := loadRenderableWorkspace(workspacePath)
	if err != nil {
		return err
	}
	content, err := renderExcalidraw(workspace.Diagram)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(workspacePath, ExcalidrawFilename), content, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", ExcalidrawFilename, err)
	}
	return nil
}

type excalidrawScene struct {
	Type     string              `json:"type"`
	Version  int                 `json:"version"`
	Source   string              `json:"source"`
	Elements []excalidrawElement `json:"elements"`
	AppState map[string]any      `json:"appState"`
	Files    map[string]any      `json:"files"`
}

type excalidrawElement map[string]any

type mermaidGraph struct {
	nodes map[string]*mermaidNode
	order []string
	edges []mermaidEdge
}

type mermaidNode struct {
	id    string
	label string
	shape string
}

type mermaidEdge struct {
	from  string
	to    string
	label string
}

func renderExcalidraw(item DiagramArtifact) ([]byte, error) {
	graph, err := parseArcMermaid(item.Mermaid)
	if err != nil {
		return nil, err
	}
	layout := layoutMermaidGraph(graph)
	elements := renderExcalidrawElements(item, graph, layout)
	scene := excalidrawScene{
		Type:     "excalidraw",
		Version:  2,
		Source:   "arc-agent",
		Elements: elements,
		AppState: map[string]any{"viewBackgroundColor": "#ffffff"},
		Files:    map[string]any{},
	}
	data, err := json.MarshalIndent(scene, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling excalidraw scene: %w", err)
	}
	return append(data, '\n'), nil
}

func parseArcMermaid(mermaid string) (mermaidGraph, error) {
	graph := mermaidGraph{nodes: map[string]*mermaidNode{}}
	for _, line := range strings.Split(mermaid, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		if strings.HasPrefix(line, "flowchart ") {
			if line != "flowchart LR" {
				return mermaidGraph{}, fmt.Errorf("excalidraw render supports flowchart LR, got %q", line)
			}
			continue
		}
		matches := mermaidEdgePattern.FindStringSubmatch(line)
		if matches == nil {
			return mermaidGraph{}, fmt.Errorf("unsupported Mermaid line for excalidraw render: %q", line)
		}
		from := graph.nodeFromRef(matches[1])
		to := graph.nodeFromRef(matches[4])
		graph.edges = append(graph.edges, mermaidEdge{
			from:  from.id,
			to:    to.id,
			label: strings.TrimSpace(matches[3]),
		})
	}
	if len(graph.nodes) == 0 {
		return mermaidGraph{}, fmt.Errorf("excalidraw render requires at least one Mermaid node")
	}
	return graph, nil
}

func (g *mermaidGraph) nodeFromRef(ref string) *mermaidNode {
	id, label, shape := parseMermaidNodeRef(ref)
	node, ok := g.nodes[id]
	if !ok {
		node = &mermaidNode{id: id, label: id, shape: "rectangle"}
		g.nodes[id] = node
		g.order = append(g.order, id)
	}
	if label != "" {
		node.label = label
	}
	if shape != "" {
		node.shape = shape
	}
	return node
}

func parseMermaidNodeRef(ref string) (string, string, string) {
	ref = strings.TrimSpace(ref)
	shapeStart := strings.IndexAny(ref, "[(")
	if shapeStart == -1 {
		return ref, "", ""
	}

	id := strings.TrimSpace(ref[:shapeStart])
	body := strings.TrimSpace(ref[shapeStart:])
	shape := "rectangle"
	if strings.HasPrefix(body, "[(") {
		shape = "database"
		body = strings.TrimPrefix(strings.TrimSuffix(body, ")]"), "[(")
	} else if strings.HasPrefix(body, "((") {
		shape = "ellipse"
		body = strings.TrimPrefix(strings.TrimSuffix(body, "))"), "((")
	} else {
		body = strings.TrimPrefix(strings.TrimSuffix(body, "]"), "[")
	}
	return id, strings.TrimSpace(body), shape
}

type excalidrawPoint struct {
	x float64
	y float64
}

func layoutMermaidGraph(graph mermaidGraph) map[string]excalidrawPoint {
	ranks := map[string]int{}
	for _, id := range graph.order {
		ranks[id] = 0
	}
	for range graph.order {
		changed := false
		for _, edge := range graph.edges {
			next := ranks[edge.from] + 1
			if next > ranks[edge.to] {
				ranks[edge.to] = next
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	columns := map[int][]string{}
	for _, id := range graph.order {
		columns[ranks[id]] = append(columns[ranks[id]], id)
	}
	var rankList []int
	for rank := range columns {
		rankList = append(rankList, rank)
	}
	sort.Ints(rankList)

	points := map[string]excalidrawPoint{}
	for _, rank := range rankList {
		ids := columns[rank]
		totalHeight := float64(len(ids))*excalidrawNodeHeight + float64(len(ids)-1)*excalidrawYGap
		startY := 120.0 - totalHeight/2
		for row, id := range ids {
			points[id] = excalidrawPoint{
				x: 80 + float64(rank)*(excalidrawNodeWidth+excalidrawXGap),
				y: startY + float64(row)*(excalidrawNodeHeight+excalidrawYGap),
			}
		}
	}
	return points
}

func renderExcalidrawElements(item DiagramArtifact, graph mermaidGraph, layout map[string]excalidrawPoint) []excalidrawElement {
	var elements []excalidrawElement
	title := strings.TrimSpace(item.Title)
	if title != "" {
		elements = append(elements, excalidrawText("title", 80, 24, title, 28, "#1e1e1e"))
	}
	for _, id := range graph.order {
		node := graph.nodes[id]
		point := layout[id]
		elements = append(elements, excalidrawShape(node, point))
		elements = append(elements, excalidrawCenteredText("text_"+id, point, node.label, 18))
	}
	for i, edge := range graph.edges {
		elements = append(elements, excalidrawArrow(i, edge, layout))
		if edge.label != "" {
			elements = append(elements, excalidrawEdgeLabel(i, edge, layout))
		}
	}
	return elements
}

func excalidrawShape(node *mermaidNode, point excalidrawPoint) excalidrawElement {
	elementType := "rectangle"
	if node.shape == "ellipse" || node.shape == "database" {
		elementType = "ellipse"
	}
	return baseElement(node.id, elementType, point.x, point.y, excalidrawNodeWidth, excalidrawNodeHeight, map[string]any{
		"backgroundColor": nodeFill(node.shape),
		"strokeColor":     nodeStroke(node.shape),
		"fillStyle":       "solid",
		"roundness":       map[string]any{"type": 3},
	})
}

func excalidrawArrow(index int, edge mermaidEdge, layout map[string]excalidrawPoint) excalidrawElement {
	from := layout[edge.from]
	to := layout[edge.to]
	startX := from.x + excalidrawNodeWidth
	startY := from.y + excalidrawNodeHeight/2
	endX := to.x
	endY := to.y + excalidrawNodeHeight/2
	if to.x < from.x {
		startX = from.x
		endX = to.x + excalidrawNodeWidth
	}
	return baseElement(fmt.Sprintf("arrow_%d", index), "arrow", startX, startY, endX-startX, endY-startY, map[string]any{
		"points":       [][]float64{{0, 0}, {endX - startX, endY - startY}},
		"endArrowhead": "arrow",
		"strokeColor":  "#1e1e1e",
	})
}

func excalidrawEdgeLabel(index int, edge mermaidEdge, layout map[string]excalidrawPoint) excalidrawElement {
	from := layout[edge.from]
	to := layout[edge.to]
	x := (from.x+excalidrawNodeWidth+to.x)/2 - textWidth(edge.label, 14)/2
	y := (from.y+to.y)/2 + excalidrawNodeHeight/2 - 24
	return excalidrawText(fmt.Sprintf("edge_label_%d", index), x, y, edge.label, 14, "#495057")
}

func excalidrawCenteredText(id string, point excalidrawPoint, text string, fontSize float64) excalidrawElement {
	width := textWidth(text, fontSize)
	x := point.x + excalidrawNodeWidth/2 - width/2
	y := point.y + excalidrawNodeHeight/2 - fontSize/2
	return excalidrawText(id, x, y, text, fontSize, "#1e1e1e")
}

func excalidrawText(id string, x float64, y float64, text string, fontSize float64, color string) excalidrawElement {
	width := textWidth(text, fontSize)
	return baseElement(id, "text", x, y, width, fontSize*1.25, map[string]any{
		"text":          text,
		"originalText":  text,
		"fontSize":      fontSize,
		"fontFamily":    1,
		"textAlign":     "left",
		"verticalAlign": "top",
		"strokeColor":   color,
		"autoResize":    true,
		"lineHeight":    1.25,
	})
}

func baseElement(id string, elementType string, x float64, y float64, width float64, height float64, extra map[string]any) excalidrawElement {
	element := excalidrawElement{
		"id":              id,
		"type":            elementType,
		"x":               x,
		"y":               y,
		"width":           width,
		"height":          height,
		"angle":           0,
		"strokeColor":     "#1e1e1e",
		"backgroundColor": "transparent",
		"fillStyle":       "hachure",
		"strokeWidth":     2,
		"strokeStyle":     "solid",
		"roughness":       1,
		"opacity":         100,
		"groupIds":        []string{},
		"frameId":         nil,
		"roundness":       nil,
		"seed":            stableSeed(id),
		"version":         1,
		"versionNonce":    stableSeed(id + ":nonce"),
		"isDeleted":       false,
		"boundElements":   nil,
		"updated":         0,
		"link":            nil,
		"locked":          false,
	}
	for key, value := range extra {
		element[key] = value
	}
	return element
}

func textWidth(text string, fontSize float64) float64 {
	width := float64(len([]rune(text))) * fontSize * 0.56
	if width < 24 {
		return 24
	}
	return width
}

func nodeFill(shape string) string {
	switch shape {
	case "database":
		return "#c3fae8"
	case "ellipse":
		return "#b2f2bb"
	default:
		return "#a5d8ff"
	}
}

func nodeStroke(shape string) string {
	switch shape {
	case "database":
		return "#0ca678"
	case "ellipse":
		return "#15803d"
	default:
		return "#2563eb"
	}
}

func stableSeed(value string) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(value))
	return int(hash.Sum32() & 0x3fffffff)
}
