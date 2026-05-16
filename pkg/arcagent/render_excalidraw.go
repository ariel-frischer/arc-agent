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

var mermaidEdgePattern = regexp.MustCompile(`^\s*(.+?)\s*(-->|-.->|<-->|<->)\s*(?:\|([^|]+)\|\s*)?(.+?)\s*$`)
var mermaidBareNodePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
var c4NodePattern = regexp.MustCompile(`^(Person|Person_Ext|System_Ext|Container|ContainerDb|ContainerQueue)\(([^,]+),\s*"([^"]+)"`)
var c4RelPattern = regexp.MustCompile(`^Rel\(([^,]+),\s*([^,]+),\s*"([^"]*)"`)

// ExcalidrawRenderOptions configures .excalidraw scene rendering.
type ExcalidrawRenderOptions struct {
	Theme string
}

// RenderExcalidraw validates a workspace and writes an editable Excalidraw scene.
func RenderExcalidraw(workspacePath string) error {
	return RenderExcalidrawWithOptions(workspacePath, ExcalidrawRenderOptions{})
}

// RenderExcalidrawWithOptions validates a workspace and writes an editable Excalidraw scene.
func RenderExcalidrawWithOptions(workspacePath string, options ExcalidrawRenderOptions) error {
	workspace, err := loadRenderableWorkspace(workspacePath)
	if err != nil {
		return err
	}
	content, err := renderExcalidraw(workspace.Diagram, options)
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
	AppState excalidrawAppState  `json:"appState"`
	Files    map[string]any      `json:"files"`
}

type excalidrawAppState struct {
	Theme               string `json:"theme,omitempty"`
	ViewBackgroundColor string `json:"viewBackgroundColor"`
}

type excalidrawElement map[string]any

type excalidrawTheme struct {
	name       string
	background string
	text       string
	mutedText  string
	arrow      string
	nodeFill   string
	nodeStroke string
	dbFill     string
	dbStroke   string
}

type mermaidGraph struct {
	nodes     map[string]*mermaidNode
	order     []string
	edges     []mermaidEdge
	direction string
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

type excalidrawRoute struct {
	points []excalidrawPoint
	label  excalidrawPoint
}

func renderExcalidraw(item DiagramArtifact, options ExcalidrawRenderOptions) ([]byte, error) {
	graph, err := parseArcMermaid(item.Mermaid)
	if err != nil {
		return nil, err
	}
	theme := normalizeExcalidrawTheme(options.Theme)
	elements, ok := renderExcalidrawWithMermaidSVG(item, graph, theme)
	if !ok {
		layout := layoutMermaidGraph(graph)
		elements = renderExcalidrawElements(item, graph, layout, theme)
	}
	scene := excalidrawScene{
		Type:     "excalidraw",
		Version:  2,
		Source:   "arc-agent",
		Elements: elements,
		AppState: excalidrawAppState{
			Theme:               theme.name,
			ViewBackgroundColor: theme.background,
		},
		Files: map[string]any{},
	}
	data, err := json.MarshalIndent(scene, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling excalidraw scene: %w", err)
	}
	return append(data, '\n'), nil
}

func parseArcMermaid(mermaid string) (mermaidGraph, error) {
	graph := mermaidGraph{nodes: map[string]*mermaidNode{}, direction: "LR"}
	for _, line := range strings.Split(stripMermaidFrontmatter(mermaid), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		if strings.HasPrefix(line, "flowchart ") || strings.HasPrefix(line, "graph ") {
			direction := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "flowchart"), "graph"))
			if direction != "LR" && direction != "TB" && direction != "TD" {
				return mermaidGraph{}, fmt.Errorf("excalidraw render supports Mermaid LR and TB flowcharts, got %q", line)
			}
			graph.direction = direction
			continue
		}
		if isIgnoredMermaidLine(line) {
			continue
		}
		if c4Node := c4NodePattern.FindStringSubmatch(line); c4Node != nil {
			node := graph.nodeFromRef(strings.TrimSpace(c4Node[2]))
			node.label = cleanMermaidLabel(c4Node[3])
			if c4Node[1] == "ContainerDb" || c4Node[1] == "ContainerQueue" {
				node.shape = "database"
			}
			continue
		}
		if c4Rel := c4RelPattern.FindStringSubmatch(line); c4Rel != nil {
			from := graph.nodeFromRef(strings.TrimSpace(c4Rel[1]))
			to := graph.nodeFromRef(strings.TrimSpace(c4Rel[2]))
			graph.edges = append(graph.edges, mermaidEdge{from: from.id, to: to.id, label: c4Rel[3]})
			continue
		}
		matches := mermaidEdgePattern.FindStringSubmatch(line)
		if matches != nil {
			from := graph.nodeFromRef(matches[1])
			to := graph.nodeFromRef(matches[4])
			graph.edges = append(graph.edges, mermaidEdge{
				from:  from.id,
				to:    to.id,
				label: strings.TrimSpace(matches[3]),
			})
			continue
		}
		if isMermaidNodeRef(line) {
			graph.nodeFromRef(line)
			continue
		}
		if mermaidBareNodePattern.MatchString(line) {
			graph.nodeFromRef(line)
			continue
		} else {
			return mermaidGraph{}, fmt.Errorf("unsupported Mermaid line for excalidraw render: %q", line)
		}
	}
	if len(graph.nodes) == 0 {
		return mermaidGraph{}, fmt.Errorf("excalidraw render requires at least one Mermaid node")
	}
	graph.edges = collapseRepeatedMermaidEdges(graph.edges)
	return graph, nil
}

func collapseRepeatedMermaidEdges(edges []mermaidEdge) []mermaidEdge {
	collapsed := make([]mermaidEdge, 0, len(edges))
	indexByKey := map[string]int{}
	for _, edge := range edges {
		key := directedEdgeKey(edge)
		index, ok := indexByKey[key]
		if !ok {
			indexByKey[key] = len(collapsed)
			collapsed = append(collapsed, edge)
			continue
		}
		collapsed[index].label = mergeMermaidEdgeLabels(collapsed[index].label, edge.label)
	}
	return collapsed
}

func mergeMermaidEdgeLabels(existing string, next string) string {
	existing = strings.TrimSpace(existing)
	next = strings.TrimSpace(next)
	switch {
	case existing == "":
		return next
	case next == "":
		return existing
	}
	for _, label := range strings.Split(existing, " / ") {
		if strings.TrimSpace(label) == next {
			return existing
		}
	}
	return existing + " / " + next
}

func stripMermaidFrontmatter(mermaid string) string {
	lines := strings.Split(mermaid, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return mermaid
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return strings.Join(lines[i+1:], "\n")
		}
	}
	return mermaid
}

func isIgnoredMermaidLine(line string) bool {
	switch {
	case line == "end":
		return true
	case line == "}":
		return true
	case line == "C4Container":
		return true
	case strings.HasPrefix(line, "title "):
		return true
	case strings.HasPrefix(line, "subgraph "):
		return true
	case strings.HasPrefix(line, "System_Boundary("):
		return true
	case strings.HasPrefix(line, "Container_Boundary("):
		return true
	case strings.HasPrefix(line, "direction "):
		return true
	case strings.HasPrefix(line, "classDef "):
		return true
	case strings.HasPrefix(line, "class "):
		return true
	case strings.HasPrefix(line, "style "):
		return true
	case strings.HasPrefix(line, "linkStyle "):
		return true
	case strings.HasPrefix(line, "UpdateRelStyle("):
		return true
	case strings.HasPrefix(line, "UpdateElementStyle("):
		return true
	default:
		return false
	}
}

func isMermaidNodeRef(line string) bool {
	id, label, _ := parseMermaidNodeRef(line)
	return id != "" && label != ""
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
	if queueStart := strings.Index(ref, ">"); queueStart != -1 && (shapeStart == -1 || queueStart < shapeStart) {
		shapeStart = queueStart
	}
	if shapeStart == -1 {
		return ref, "", ""
	}

	id := strings.TrimSpace(ref[:shapeStart])
	body := strings.TrimSpace(ref[shapeStart:])
	shape := "rectangle"
	if strings.HasPrefix(body, "[(") || strings.HasPrefix(body, "((") && strings.HasSuffix(body, ")]") {
		shape = "database"
		body = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSuffix(body, ")]"), "[("), "((")
	} else if strings.HasPrefix(body, "((") {
		shape = "ellipse"
		body = strings.TrimPrefix(strings.TrimSuffix(body, "))"), "((")
	} else if strings.HasPrefix(body, ">") {
		body = strings.TrimPrefix(strings.TrimSuffix(body, "]"), ">")
	} else {
		body = strings.TrimPrefix(strings.TrimSuffix(body, "]"), "[")
	}
	return id, cleanMermaidLabel(body), shape
}

func cleanMermaidLabel(label string) string {
	label = strings.TrimSpace(label)
	label = strings.Trim(label, `"`)
	label = strings.ReplaceAll(label, "<br/>", "\n")
	label = strings.ReplaceAll(label, "<br>", "\n")
	label = strings.ReplaceAll(label, "<br />", "\n")
	label = strings.ReplaceAll(label, `\n`, "\n")
	return strings.TrimSpace(label)
}

type excalidrawPoint struct {
	x float64
	y float64
}

func layoutMermaidGraph(graph mermaidGraph) map[string]excalidrawPoint {
	ranks := rankMermaidGraph(graph)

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
			if graph.direction == "TB" || graph.direction == "TD" {
				totalWidth := float64(len(ids))*excalidrawNodeWidth + float64(len(ids)-1)*excalidrawXGap
				points[id] = excalidrawPoint{
					x: 220 - totalWidth/2 + float64(row)*(excalidrawNodeWidth+excalidrawXGap),
					y: 80 + float64(rank)*(excalidrawNodeHeight+excalidrawYGap),
				}
			} else {
				points[id] = excalidrawPoint{
					x: 80 + float64(rank)*(excalidrawNodeWidth+excalidrawXGap),
					y: startY + float64(row)*(excalidrawNodeHeight+excalidrawYGap),
				}
			}
		}
	}
	return points
}

func rankMermaidGraph(graph mermaidGraph) map[string]int {
	ranks := map[string]int{}
	indegree := map[string]int{}
	outgoing := map[string][]string{}
	for _, id := range graph.order {
		ranks[id] = -1
	}
	for _, edge := range graph.edges {
		if edge.from == edge.to {
			continue
		}
		outgoing[edge.from] = append(outgoing[edge.from], edge.to)
		indegree[edge.to]++
	}

	var queue []string
	for _, id := range graph.order {
		if indegree[id] == 0 {
			ranks[id] = 0
			queue = append(queue, id)
		}
	}
	if len(queue) == 0 && len(graph.order) > 0 {
		ranks[graph.order[0]] = 0
		queue = append(queue, graph.order[0])
	}

	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, next := range outgoing[id] {
			if ranks[next] != -1 {
				continue
			}
			ranks[next] = ranks[id] + 1
			queue = append(queue, next)
		}
	}
	for _, id := range graph.order {
		if ranks[id] == -1 {
			ranks[id] = 0
		}
	}
	return ranks
}

func renderExcalidrawElements(item DiagramArtifact, graph mermaidGraph, layout map[string]excalidrawPoint, theme excalidrawTheme) []excalidrawElement {
	var elements []excalidrawElement
	routes := routeExcalidrawEdges(graph, layout)
	for _, id := range graph.order {
		node := graph.nodes[id]
		point := layout[id]
		elements = append(elements, excalidrawShape(node, point, theme))
		elements = append(elements, excalidrawCenteredText("text_"+id, point, node.label, 18, theme.text))
	}
	for i, edge := range graph.edges {
		route := routes[i]
		elements = append(elements, excalidrawArrow(i, route, theme))
		if edge.label != "" {
			elements = append(elements, excalidrawEdgeLabel(i, edge.label, route, theme))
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

func routeExcalidrawEdges(graph mermaidGraph, layout map[string]excalidrawPoint) map[int]excalidrawRoute {
	pairIndexes := map[string][]int{}
	for i, edge := range graph.edges {
		pairIndexes[edgePairKey(edge)] = append(pairIndexes[edgePairKey(edge)], i)
	}

	routes := map[int]excalidrawRoute{}
	pairOrdinal := map[string]int{}
	for i, edge := range graph.edges {
		key := edgePairKey(edge)
		ordinal := pairOrdinal[key]
		pairOrdinal[key]++
		offset := centeredOffset(ordinal, len(pairIndexes[key]), 24)
		routes[i] = routeExcalidrawEdge(edge, layout, offset)
	}
	return routes
}

func edgePairKey(edge mermaidEdge) string {
	if edge.from < edge.to {
		return edge.from + "\x00" + edge.to
	}
	return edge.to + "\x00" + edge.from
}

func directedEdgeKey(edge mermaidEdge) string {
	return edge.from + "\x00" + edge.to
}

func centeredOffset(index int, count int, gap float64) float64 {
	return (float64(index) - float64(count-1)/2) * gap
}

func routeExcalidrawEdge(edge mermaidEdge, layout map[string]excalidrawPoint, offset float64) excalidrawRoute {
	from := layout[edge.from]
	to := layout[edge.to]
	if edge.from == edge.to {
		return routeSelfLoop(from)
	}

	fromCenter := excalidrawPoint{x: from.x + excalidrawNodeWidth/2, y: from.y + excalidrawNodeHeight/2}
	toCenter := excalidrawPoint{x: to.x + excalidrawNodeWidth/2, y: to.y + excalidrawNodeHeight/2}
	if absFloat(toCenter.x-fromCenter.x) >= absFloat(toCenter.y-fromCenter.y) {
		return routeHorizontalEdge(from, to, offset)
	}
	return routeVerticalEdge(from, to, offset)
}

func routeHorizontalEdge(from excalidrawPoint, to excalidrawPoint, offset float64) excalidrawRoute {
	startX := from.x + excalidrawNodeWidth
	endX := to.x
	if to.x < from.x {
		startX = from.x
		endX = to.x + excalidrawNodeWidth
	}
	startY := from.y + excalidrawNodeHeight/2 + offset
	endY := to.y + excalidrawNodeHeight/2 + offset
	midX := startX + (endX-startX)/2
	points := []excalidrawPoint{
		{x: startX, y: startY},
		{x: midX, y: startY},
		{x: midX, y: endY},
		{x: endX, y: endY},
	}
	return excalidrawRoute{
		points: points,
		label:  excalidrawPoint{x: midX, y: (startY + endY) / 2},
	}
}

func routeVerticalEdge(from excalidrawPoint, to excalidrawPoint, offset float64) excalidrawRoute {
	startY := from.y + excalidrawNodeHeight
	endY := to.y
	if to.y < from.y {
		startY = from.y
		endY = to.y + excalidrawNodeHeight
	}
	startX := from.x + excalidrawNodeWidth/2 + offset
	endX := to.x + excalidrawNodeWidth/2 + offset
	midY := startY + (endY-startY)/2
	points := []excalidrawPoint{
		{x: startX, y: startY},
		{x: startX, y: midY},
		{x: endX, y: midY},
		{x: endX, y: endY},
	}
	return excalidrawRoute{
		points: points,
		label:  excalidrawPoint{x: (startX + endX) / 2, y: midY},
	}
}

func routeSelfLoop(node excalidrawPoint) excalidrawRoute {
	start := excalidrawPoint{x: node.x + excalidrawNodeWidth, y: node.y + excalidrawNodeHeight*0.35}
	points := []excalidrawPoint{
		start,
		{x: node.x + excalidrawNodeWidth + 54, y: node.y - 28},
		{x: node.x + excalidrawNodeWidth + 54, y: node.y + excalidrawNodeHeight + 28},
		{x: node.x + excalidrawNodeWidth, y: node.y + excalidrawNodeHeight*0.65},
	}
	return excalidrawRoute{
		points: points,
		label:  excalidrawPoint{x: node.x + excalidrawNodeWidth + 58, y: node.y + excalidrawNodeHeight/2},
	}
}

func excalidrawShape(node *mermaidNode, point excalidrawPoint, theme excalidrawTheme) excalidrawElement {
	elementType := "rectangle"
	if node.shape == "ellipse" || node.shape == "database" {
		elementType = "ellipse"
	}
	return baseElement(node.id, elementType, point.x, point.y, excalidrawNodeWidth, excalidrawNodeHeight, map[string]any{
		"backgroundColor": nodeFill(node.shape, theme),
		"strokeColor":     nodeStroke(node.shape, theme),
		"fillStyle":       "solid",
		"roundness":       map[string]any{"type": 3},
	})
}

func excalidrawArrow(index int, route excalidrawRoute, theme excalidrawTheme) excalidrawElement {
	start := route.points[0]
	end := route.points[len(route.points)-1]
	return baseElement(fmt.Sprintf("arrow_%d", index), "arrow", start.x, start.y, end.x-start.x, end.y-start.y, map[string]any{
		"points":       relativeExcalidrawPoints(route.points),
		"endArrowhead": "arrow",
		"strokeColor":  theme.arrow,
	})
}

func relativeExcalidrawPoints(points []excalidrawPoint) [][]float64 {
	origin := points[0]
	relative := make([][]float64, 0, len(points))
	for _, point := range points {
		relative = append(relative, []float64{point.x - origin.x, point.y - origin.y})
	}
	return relative
}

func excalidrawEdgeLabel(index int, label string, route excalidrawRoute, theme excalidrawTheme) excalidrawElement {
	label = cleanMermaidLabel(label)
	x := route.label.x - textWidth(label, 14)/2
	y := route.label.y - 20
	return excalidrawText(fmt.Sprintf("edge_label_%d", index), x, y, label, 14, theme.mutedText)
}

func excalidrawCenteredText(id string, point excalidrawPoint, text string, fontSize float64, color string) excalidrawElement {
	width := textWidth(text, fontSize)
	x := point.x + excalidrawNodeWidth/2 - width/2
	y := point.y + excalidrawNodeHeight/2 - fontSize/2
	return excalidrawText(id, x, y, text, fontSize, color)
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

func nodeFill(shape string, theme excalidrawTheme) string {
	switch shape {
	case "database":
		return theme.dbFill
	case "ellipse":
		return theme.nodeFill
	default:
		return theme.nodeFill
	}
}

func nodeStroke(shape string, theme excalidrawTheme) string {
	switch shape {
	case "database":
		return theme.dbStroke
	case "ellipse":
		return theme.nodeStroke
	default:
		return theme.nodeStroke
	}
}

func normalizeExcalidrawTheme(theme string) excalidrawTheme {
	theme = strings.TrimSpace(theme)
	if theme == "" || strings.EqualFold(theme, "dark") {
		return excalidrawTheme{
			name:       "dark",
			background: "#18181b",
			text:       "#e5e5e5",
			mutedText:  "#cbd5e1",
			arrow:      "#e5e5e5",
			nodeFill:   "#1e3a5f",
			nodeStroke: "#4a9eed",
			dbFill:     "#1a4d4d",
			dbStroke:   "#2dd4bf",
		}
	}
	return excalidrawTheme{
		name:       "light",
		background: "#ffffff",
		text:       "#1e1e1e",
		mutedText:  "#495057",
		arrow:      "#1e1e1e",
		nodeFill:   "#a5d8ff",
		nodeStroke: "#2563eb",
		dbFill:     "#c3fae8",
		dbStroke:   "#0ca678",
	}
}

func stableSeed(value string) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(value))
	return int(hash.Sum32() & 0x3fffffff)
}

func absFloat(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

type excalidrawBounds struct {
	minX float64
	minY float64
	maxX float64
	maxY float64
}

func (bounds excalidrawBounds) width() float64 {
	return bounds.maxX - bounds.minX
}

func excalidrawElementsBounds(elements []excalidrawElement) excalidrawBounds {
	bounds := excalidrawBounds{minX: 1<<31 - 1, minY: 1<<31 - 1, maxX: -1 << 31, maxY: -1 << 31}
	for _, element := range elements {
		x := elementFloat(element, "x")
		y := elementFloat(element, "y")
		width := elementFloat(element, "width")
		height := elementFloat(element, "height")
		minX := minFloat(x, x+width)
		maxX := maxFloat(x, x+width)
		minY := minFloat(y, y+height)
		maxY := maxFloat(y, y+height)
		bounds.minX = minFloat(bounds.minX, minX)
		bounds.minY = minFloat(bounds.minY, minY)
		bounds.maxX = maxFloat(bounds.maxX, maxX)
		bounds.maxY = maxFloat(bounds.maxY, maxY)
	}
	if len(elements) == 0 {
		return excalidrawBounds{}
	}
	return bounds
}

func normalizeExcalidrawElementPositions(elements []excalidrawElement, marginX float64, marginY float64) {
	bounds := excalidrawElementsBounds(elements)
	deltaX := marginX - bounds.minX
	deltaY := marginY - bounds.minY
	for _, element := range elements {
		element["x"] = elementFloat(element, "x") + deltaX
		element["y"] = elementFloat(element, "y") + deltaY
	}
}

func elementFloat(element excalidrawElement, key string) float64 {
	value, _ := element[key].(float64)
	return value
}

func minFloat(a float64, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a float64, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
