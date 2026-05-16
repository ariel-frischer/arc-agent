package arcagent

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const excalidrawSVGLayoutTimeout = mermaidValidationTimeout

var svgTranslatePattern = regexp.MustCompile(`translate\(\s*([-\d.]+)(?:[,\s]+([-\d.]+))?\s*\)`)
var svgDatabaseArcPattern = regexp.MustCompile(`a([-\d.]+),([-\d.]+)`)
var svgDatabaseHeightPattern = regexp.MustCompile(`l0,([-\d.]+)`)
var svgNumberPattern = regexp.MustCompile(`[-+]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][-+]?\d+)?`)

type svgLayoutNode struct {
	id     string
	text   string
	shape  string
	x      float64
	y      float64
	width  float64
	height float64
}

type svgLayoutEdge struct {
	id     string
	points []excalidrawPoint
	label  svgLayoutLabel
}

type svgLayoutLabel struct {
	id   string
	text string
	x    float64
	y    float64
}

type svgLayout struct {
	nodes []svgLayoutNode
	edges []svgLayoutEdge
}

func renderExcalidrawWithMermaidSVG(item DiagramArtifact, graph mermaidGraph, theme excalidrawTheme) ([]excalidrawElement, bool) {
	svg, err := renderMermaidSVGForExcalidraw(item.Mermaid)
	if err != nil {
		return nil, false
	}
	layout, err := parseMermaidSVGLayout(svg)
	if err != nil || len(layout.nodes) == 0 || len(layout.edges) == 0 {
		return nil, false
	}
	return renderExcalidrawSVGLayoutElements(item, graph, layout, theme), true
}

func renderMermaidSVGForExcalidraw(mermaid string) ([]byte, error) {
	if _, err := exec.LookPath("mmdc"); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "arc-agent-excalidraw-svg-*")
	if err != nil {
		return nil, fmt.Errorf("creating temp dir: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()

	input := filepath.Join(dir, "diagram.mmd")
	output := filepath.Join(dir, "diagram.svg")
	if err := os.WriteFile(input, []byte(strings.TrimSpace(mermaid)+"\n"), 0o600); err != nil {
		return nil, fmt.Errorf("writing temp mermaid file: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), excalidrawSVGLayoutTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "mmdc", "-q", "-i", input, "-o", output).CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("mmdc timed out after %s", excalidrawSVGLayoutTimeout)
	}
	if err != nil {
		return nil, fmt.Errorf("mmdc: %s", strings.TrimSpace(string(out)))
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return nil, fmt.Errorf("reading rendered mermaid SVG: %w", err)
	}
	return data, nil
}

func parseMermaidSVGLayout(svg []byte) (svgLayout, error) {
	decoder := xml.NewDecoder(strings.NewReader(string(svg)))
	var layout svgLayout
	labelsByID := map[string]svgLayoutLabel{}
	var node *svgLayoutNode
	var label *svgLayoutLabel
	var labelDepth int
	var nodeDepth int

	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return svgLayout{}, err
		}
		switch item := token.(type) {
		case xml.StartElement:
			attrs := svgAttrs(item.Attr)
			if item.Name.Local == "path" && attrs["data-edge"] == "true" {
				if edge, ok := parseSVGLayoutEdge(attrs); ok {
					layout.edges = append(layout.edges, edge)
				}
			}
			if node != nil {
				nodeDepth++
				applySVGNodeElement(node, item.Name.Local, attrs)
			}
			if label != nil {
				labelDepth++
				if id := attrs["data-id"]; id != "" {
					label.id = id
				}
				if transform := attrs["transform"]; transform != "" {
					x, y, ok := parseSVGTranslate(transform)
					if ok {
						label.x += x
						label.y += y
					}
				}
			}
			if item.Name.Local != "g" {
				continue
			}
			className := attrs["class"]
			if node == nil && svgClassHas(className, "node") && !svgClassHas(className, "edgeLabel") {
				id := mermaidSVGNodeID(attrs["id"])
				if id == "" {
					continue
				}
				x, y, _ := parseSVGTranslate(attrs["transform"])
				node = &svgLayoutNode{id: id, shape: "rectangle", x: x, y: y}
				nodeDepth = 1
				continue
			}
			if label == nil && svgClassHas(className, "edgeLabel") {
				x, y, _ := parseSVGTranslate(attrs["transform"])
				label = &svgLayoutLabel{x: x, y: y}
				labelDepth = 1
			}
		case xml.EndElement:
			if node != nil {
				nodeDepth--
				if nodeDepth == 0 {
					if node.width > 0 && node.height > 0 {
						if strings.TrimSpace(node.text) == "" {
							node.text = node.id
						}
						node.text = strings.Join(strings.Fields(node.text), " ")
						layout.nodes = append(layout.nodes, *node)
					}
					node = nil
				}
			}
			if label != nil {
				labelDepth--
				if labelDepth == 0 {
					if label.id != "" && strings.TrimSpace(label.text) != "" {
						label.text = strings.Join(strings.Fields(label.text), " ")
						labelsByID[label.id] = *label
					}
					label = nil
				}
			}
		case xml.CharData:
			text := strings.TrimSpace(string(item))
			if text == "" {
				continue
			}
			if node != nil {
				node.text += " " + text
			}
			if label != nil {
				label.text += " " + text
			}
		}
	}

	for i := range layout.edges {
		if label, ok := labelsByID[layout.edges[i].id]; ok {
			layout.edges[i].label = label
		}
	}
	return layout, nil
}

func renderExcalidrawSVGLayoutElements(item DiagramArtifact, graph mermaidGraph, layout svgLayout, theme excalidrawTheme) []excalidrawElement {
	var elements []excalidrawElement
	for _, node := range layout.nodes {
		point := excalidrawPoint{x: node.x, y: node.y}
		renderNode := &mermaidNode{id: node.id, label: node.text, shape: node.shape}
		elements = append(elements, excalidrawSVGShape(renderNode, point, node.width, node.height, theme))
		elements = append(elements, excalidrawCenteredSizedText("text_"+node.id, point, node.width, node.height, node.text, 18, theme.text))
	}
	collapsedEdgeLabels := mermaidEdgeLabelsByKey(graph.edges)
	renderedEdgeKeys := map[string]bool{}
	for _, edge := range layout.edges {
		if len(edge.points) < 2 {
			continue
		}
		if key, label, ok := svgLayoutEdgeKey(edge.id, collapsedEdgeLabels); ok {
			if renderedEdgeKeys[key] {
				continue
			}
			renderedEdgeKeys[key] = true
			edge.label.text = label
		}
		elements = append(elements, excalidrawSVGArrow(edge, theme))
		if edge.label.text != "" {
			elements = append(elements, excalidrawSVGEdgeLabel(edge, theme))
		}
	}
	if title := strings.TrimSpace(item.Title); title != "" {
		bounds := excalidrawElementsBounds(elements)
		titleWidth := textWidth(title, 28)
		titleX := bounds.minX + (bounds.width()-titleWidth)/2
		titleY := bounds.minY - 64
		elements = append([]excalidrawElement{excalidrawText("title", titleX, titleY, title, 28, theme.text)}, elements...)
	}
	normalizeExcalidrawElementPositions(elements, 80, 40)
	return elements
}

func mermaidEdgeLabelsByKey(edges []mermaidEdge) map[string]string {
	labels := map[string]string{}
	for _, edge := range edges {
		labels[directedEdgeKey(edge)] = edge.label
	}
	return labels
}

func svgLayoutEdgeKey(id string, labelsByKey map[string]string) (string, string, bool) {
	for key, label := range labelsByKey {
		parts := strings.Split(key, "\x00")
		if len(parts) != 2 {
			continue
		}
		prefix := "L_" + parts[0] + "_" + parts[1] + "_"
		if !strings.HasPrefix(id, prefix) {
			continue
		}
		if !isDigitsOnly(strings.TrimPrefix(id, prefix)) {
			continue
		}
		return key, label, true
	}
	return "", "", false
}

func isDigitsOnly(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func excalidrawSVGShape(node *mermaidNode, point excalidrawPoint, width float64, height float64, theme excalidrawTheme) excalidrawElement {
	elementType := "rectangle"
	if node.shape == "ellipse" || node.shape == "database" {
		elementType = "ellipse"
	}
	return baseElement(node.id, elementType, point.x, point.y, width, height, map[string]any{
		"backgroundColor": nodeFill(node.shape, theme),
		"strokeColor":     nodeStroke(node.shape, theme),
		"fillStyle":       "solid",
		"roundness":       map[string]any{"type": 3},
	})
}

func excalidrawCenteredSizedText(id string, point excalidrawPoint, width float64, height float64, text string, fontSize float64, color string) excalidrawElement {
	textBoxWidth := textWidth(text, fontSize)
	x := point.x + width/2 - textBoxWidth/2
	y := point.y + height/2 - fontSize/2
	return excalidrawText(id, x, y, text, fontSize, color)
}

func excalidrawSVGArrow(edge svgLayoutEdge, theme excalidrawTheme) excalidrawElement {
	start := edge.points[0]
	end := edge.points[len(edge.points)-1]
	return baseElement("arrow_"+edge.id, "arrow", start.x, start.y, end.x-start.x, end.y-start.y, map[string]any{
		"points":       relativeExcalidrawPoints(edge.points),
		"endArrowhead": "arrow",
		"strokeColor":  theme.arrow,
		"roundness":    map[string]any{"type": 2},
	})
}

func excalidrawSVGEdgeLabel(edge svgLayoutEdge, theme excalidrawTheme) excalidrawElement {
	x := edge.label.x - textWidth(edge.label.text, 14)/2
	y := edge.label.y - 14
	return excalidrawText("edge_label_"+edge.id, x, y, edge.label.text, 14, theme.mutedText)
}

func applySVGNodeElement(node *svgLayoutNode, elementName string, attrs map[string]string) {
	if elementName == "g" && svgClassHas(attrs["class"], "label-container") {
		x, y, ok := parseSVGTranslate(attrs["transform"])
		if ok {
			node.x += x
			node.y += y
		}
		return
	}
	if elementName == "rect" && svgClassHas(attrs["class"], "label-container") {
		x := parseSVGFloat(attrs["x"])
		y := parseSVGFloat(attrs["y"])
		node.x += x
		node.y += y
		node.width = parseSVGFloat(attrs["width"])
		node.height = parseSVGFloat(attrs["height"])
		return
	}
	if elementName == "path" && svgClassHas(attrs["class"], "label-container") {
		x, y, _ := parseSVGTranslate(attrs["transform"])
		width, height, ok := parseSVGDatabasePathSize(attrs["d"])
		if !ok {
			return
		}
		node.shape = "database"
		node.x += x
		node.y += y
		node.width = width
		node.height = height
		return
	}
	if elementName == "path" && node.width == 0 && node.height == 0 {
		x, y, width, height, ok := parseSVGPathBounds(attrs["d"])
		if !ok {
			return
		}
		node.x += x
		node.y += y
		node.width = width
		node.height = height
	}
}

func parseSVGLayoutEdge(attrs map[string]string) (svgLayoutEdge, bool) {
	points, ok := parseSVGDataPoints(attrs["data-points"])
	if !ok {
		return svgLayoutEdge{}, false
	}
	id := attrs["data-id"]
	if id == "" {
		id = stableSVGEdgeID(points)
	}
	return svgLayoutEdge{id: id, points: points}, true
}

func parseSVGDataPoints(encoded string) ([]excalidrawPoint, bool) {
	if encoded == "" {
		return nil, false
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, false
	}
	var raw []struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, false
	}
	points := make([]excalidrawPoint, 0, len(raw))
	for _, point := range raw {
		if len(points) > 0 {
			prev := points[len(points)-1]
			if absFloat(prev.x-point.X) < 0.5 && absFloat(prev.y-point.Y) < 0.5 {
				continue
			}
		}
		points = append(points, excalidrawPoint{x: point.X, y: point.Y})
	}
	return points, len(points) >= 2
}

func parseSVGDatabasePathSize(path string) (float64, float64, bool) {
	arc := svgDatabaseArcPattern.FindStringSubmatch(path)
	if arc == nil {
		return 0, 0, false
	}
	rx := parseSVGFloat(arc[1])
	ry := parseSVGFloat(arc[2])
	height := ry * 2
	if vertical := svgDatabaseHeightPattern.FindStringSubmatch(path); vertical != nil {
		height += absFloat(parseSVGFloat(vertical[1]))
	}
	return rx * 2, height, rx > 0 && height > 0
}

func parseSVGPathBounds(path string) (float64, float64, float64, float64, bool) {
	values := svgNumberPattern.FindAllString(path, -1)
	if len(values) < 4 {
		return 0, 0, 0, 0, false
	}
	minX := parseSVGFloat(values[0])
	maxX := minX
	minY := parseSVGFloat(values[1])
	maxY := minY
	for i := 2; i+1 < len(values); i += 2 {
		x := parseSVGFloat(values[i])
		y := parseSVGFloat(values[i+1])
		minX = minFloat(minX, x)
		maxX = maxFloat(maxX, x)
		minY = minFloat(minY, y)
		maxY = maxFloat(maxY, y)
	}
	width := maxX - minX
	height := maxY - minY
	return minX, minY, width, height, width > 0 && height > 0
}

func parseSVGTranslate(transform string) (float64, float64, bool) {
	match := svgTranslatePattern.FindStringSubmatch(transform)
	if match == nil {
		return 0, 0, false
	}
	x := parseSVGFloat(match[1])
	y := 0.0
	if len(match) > 2 && match[2] != "" {
		y = parseSVGFloat(match[2])
	}
	return x, y, true
}

func mermaidSVGNodeID(id string) string {
	const marker = "flowchart-"
	index := strings.Index(id, marker)
	if index == -1 {
		return ""
	}
	rest := id[index+len(marker):]
	lastDash := strings.LastIndex(rest, "-")
	if lastDash == -1 {
		return rest
	}
	return rest[:lastDash]
}

func stableSVGEdgeID(points []excalidrawPoint) string {
	return fmt.Sprintf("%d", stableSeed(fmt.Sprintf("%v", points)))
}

func svgAttrs(attrs []xml.Attr) map[string]string {
	values := map[string]string{}
	for _, attr := range attrs {
		values[attr.Name.Local] = attr.Value
	}
	return values
}

func svgClassHas(className string, want string) bool {
	for _, class := range strings.Fields(className) {
		if class == want {
			return true
		}
	}
	return false
}

func parseSVGFloat(value string) float64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	number, _ := strconv.ParseFloat(value, 64)
	return number
}
