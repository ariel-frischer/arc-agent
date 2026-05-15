package arcagent

import (
	"context"
	"fmt"
	"html"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const mermaidRenderTimeout = 30 * time.Second
const (
	mermaidPNGScale        = "2"
	mermaidMinRenderWidth  = 800
	mermaidMinRenderHeight = 600
)

// RenderMarkdown validates a workspace and writes a deterministic DESIGN.md.
func RenderMarkdown(workspacePath string) error {
	workspace, err := loadRenderableWorkspace(workspacePath)
	if err != nil {
		return err
	}
	content := renderMarkdown(workspace)
	if err := os.WriteFile(filepath.Join(workspacePath, MarkdownFilename), []byte(content), 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", MarkdownFilename, err)
	}
	return nil
}

// RenderMermaid validates a workspace and writes the canonical diagram.mmd.
func RenderMermaid(workspacePath string) error {
	workspace, err := loadRenderableWorkspace(workspacePath)
	if err != nil {
		return err
	}
	content := renderMermaid(workspace.Diagram)
	if err := os.WriteFile(filepath.Join(workspacePath, MermaidFilename), []byte(content), 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", MermaidFilename, err)
	}
	return nil
}

// RenderSVG validates a workspace and renders diagram.svg with Mermaid CLI.
func RenderSVG(workspacePath string) error {
	return renderMermaidImage(workspacePath, SVGFilename)
}

// RenderPNG validates a workspace and renders diagram.png with Mermaid CLI.
func RenderPNG(workspacePath string) error {
	return renderMermaidImage(workspacePath, PNGFilename)
}

func renderMermaidImage(workspacePath string, filename string) error {
	workspace, err := loadRenderableWorkspace(workspacePath)
	if err != nil {
		return err
	}
	if _, err := exec.LookPath("mmdc"); err != nil {
		return fmt.Errorf("mmdc not found in PATH; install @mermaid-js/mermaid-cli")
	}

	dir, err := os.MkdirTemp("", "arc-agent-render-*")
	if err != nil {
		return fmt.Errorf("creating temp dir: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()

	input := filepath.Join(dir, MermaidFilename)
	if err := os.WriteFile(input, []byte(renderMermaid(workspace.Diagram)), 0o600); err != nil {
		return fmt.Errorf("writing temp mermaid file: %w", err)
	}

	output := filepath.Join(workspacePath, filename)
	if filename == PNGFilename {
		probe := filepath.Join(dir, SVGFilename)
		if err := runMMDC(input, probe); err != nil {
			return fmt.Errorf("probing Mermaid size: %w", err)
		}
		size, ok, err := svgNaturalDimensions(probe)
		if err != nil {
			return fmt.Errorf("reading Mermaid SVG probe: %w", err)
		}
		if !ok {
			return fmt.Errorf("reading Mermaid SVG probe: missing viewBox dimensions")
		}
		width := strconv.Itoa(int(math.Ceil(math.Max(size.Width, mermaidMinRenderWidth))))
		height := strconv.Itoa(int(math.Ceil(math.Max(size.Height, mermaidMinRenderHeight))))
		if err := runMMDC(input, output, "-w", width, "-H", height, "-s", mermaidPNGScale); err != nil {
			return err
		}
		return nil
	}

	if err := runMMDC(input, output); err != nil {
		return err
	}
	if err := setSVGNaturalDimensions(output); err != nil {
		return fmt.Errorf("normalizing %s dimensions: %w", filename, err)
	}
	return nil
}

func runMMDC(input string, output string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), mermaidRenderTimeout)
	defer cancel()
	fullArgs := append([]string{"-q"}, args...)
	fullArgs = append(fullArgs, "-i", input, "-o", output)
	out, err := exec.CommandContext(ctx, "mmdc", fullArgs...).CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("mmdc timed out after %s", mermaidRenderTimeout)
	}
	if err != nil {
		message := strings.TrimSpace(string(out))
		if message == "" {
			message = err.Error()
		}
		return fmt.Errorf("mmdc: %s", message)
	}
	return nil
}

type svgDimensions struct {
	Width  float64
	Height float64
}

func svgNaturalDimensions(path string) (svgDimensions, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return svgDimensions{}, false, err
	}
	return parseSVGViewBoxDimensions(string(data))
}

func parseSVGViewBoxDimensions(content string) (svgDimensions, bool, error) {
	viewBox := regexp.MustCompile(`viewBox="[-0-9.]+ [-0-9.]+ ([0-9.]+) ([0-9.]+)"`).FindStringSubmatch(content)
	if len(viewBox) != 3 {
		return svgDimensions{}, false, nil
	}
	width, err := strconv.ParseFloat(viewBox[1], 64)
	if err != nil {
		return svgDimensions{}, false, err
	}
	height, err := strconv.ParseFloat(viewBox[2], 64)
	if err != nil {
		return svgDimensions{}, false, err
	}
	return svgDimensions{Width: width, Height: height}, true, nil
}

func setSVGNaturalDimensions(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	content := string(data)
	size, ok, err := parseSVGViewBoxDimensions(content)
	if err != nil || !ok {
		return err
	}
	width := strconv.FormatFloat(size.Width, 'f', -1, 64)
	height := strconv.FormatFloat(size.Height, 'f', -1, 64)
	content = regexp.MustCompile(`width="[^"]*"`).ReplaceAllString(content, `width="`+width+`"`)
	if regexp.MustCompile(`height="[^"]*"`).MatchString(content) {
		content = regexp.MustCompile(`height="[^"]*"`).ReplaceAllString(content, `height="`+height+`"`)
	} else {
		content = strings.Replace(content, `width="`+width+`"`, `width="`+width+`" height="`+height+`"`, 1)
	}
	return os.WriteFile(path, []byte(content), 0o600)
}

func loadRenderableWorkspace(workspacePath string) (workspaceArtifacts, error) {
	report, err := ValidateWorkspaceSources(workspacePath)
	if err != nil {
		return workspaceArtifacts{}, fmt.Errorf("validating workspace: %w", err)
	}
	if !report.Valid() {
		return workspaceArtifacts{}, fmt.Errorf("validating workspace: %s", report.Error())
	}
	workspace, err := loadWorkspace(workspacePath, ValidationOptions{MermaidValidation: MermaidValidationStrict}, &ValidationReport{})
	if err != nil {
		return workspaceArtifacts{}, fmt.Errorf("loading workspace: %w", err)
	}
	return workspace, nil
}

func renderMarkdown(workspace workspaceArtifacts) string {
	var b strings.Builder
	writeHeading(&b, "Understanding the Problem")
	writeParagraph(&b, workspace.Requirements.Problem)
	writeRequirements(&b, workspace.Requirements)
	writeEntities(&b, workspace.Entities)
	writeAPI(&b, workspace.API)
	writeDesign(&b, workspace.HighLevelDesign)
	writeDiagram(&b, workspace.Diagram)
	writeDeepDives(&b, workspace.DeepDives)
	writeReview(&b, workspace.DeepDives.Review)
	writeKeyDecisions(&b, workspace.HighLevelDesign.KeyDecisions)
	return b.String()
}

func writeRequirements(b *strings.Builder, item RequirementsArtifact) {
	writeHeading(b, "Functional Requirements")
	for _, req := range item.FunctionalRequirements {
		writeBullet(b, req.ID+": "+req.Description)
	}
	writeBlankLineIfPresent(b, len(item.FunctionalRequirements))
	writeHeading(b, "Non-Functional Requirements")
	for _, req := range item.NonFunctionalRequirements {
		writeBullet(b, req.ID+" ("+req.Category+"): "+req.Description+" Target: "+req.MeasurableTarget)
	}
	writeBlankLineIfPresent(b, len(item.NonFunctionalRequirements))
	writeHeading(b, "Out of Scope")
	writeBullets(b, item.OutOfScope)
}

func writeEntities(b *strings.Builder, item EntitiesArtifact) {
	writeHeading(b, "Core Entities")
	for _, entity := range item.Entities {
		writeBullet(b, entity.Name+": "+entity.Description)
	}
	writeBlankLineIfPresent(b, len(item.Entities))
}

func writeAPI(b *strings.Builder, item APIArtifact) {
	writeHeading(b, "API or System Interface")
	writeParagraph(b, "Interface style: "+item.InterfaceStyle)
	for _, group := range item.Groups {
		writeParagraph(b, group.Name)
		for _, endpoint := range group.Endpoints {
			writeBullet(b, endpoint.Method+" "+endpoint.Path+": "+endpoint.Description)
		}
		writeBlankLineIfPresent(b, len(group.Endpoints))
	}
}

func writeDesign(b *strings.Builder, item HighLevelDesignArtifact) {
	writeHeading(b, "High-Level Design")
	writeParagraph(b, item.Summary)
	for _, component := range item.Components {
		writeBullet(b, component.Name+": "+component.Description)
		if strings.TrimSpace(component.Rationale) != "" {
			b.WriteString("  Rationale: ")
			b.WriteString(component.Rationale)
			b.WriteString("\n")
		}
		if len(component.OperationalConcerns) > 0 {
			b.WriteString("  Operational concerns:\n")
			for _, concern := range component.OperationalConcerns {
				b.WriteString("  - ")
				b.WriteString(concern)
				b.WriteString("\n")
			}
		}
	}
	writeBlankLineIfPresent(b, len(item.Components))
}

func writeDiagram(b *strings.Builder, item DiagramArtifact) {
	writeHeading(b, "Mermaid Diagram")
	writeCenteredDiagramMetadata(b, item)
	b.WriteString("```mermaid\n")
	b.WriteString(strings.TrimRight(item.Mermaid, "\n"))
	b.WriteString("\n```\n\n")
}

func writeCenteredDiagramMetadata(b *strings.Builder, item DiagramArtifact) {
	title := strings.TrimSpace(item.Title)
	if title != "" {
		b.WriteString(`<h3 align="center">`)
		b.WriteString(html.EscapeString(title))
		b.WriteString("</h3>\n\n")
	}
	for _, paragraph := range descriptionParagraphs(item.Description) {
		b.WriteString(`<p align="center"><sub>`)
		b.WriteString(html.EscapeString(paragraph))
		b.WriteString("</sub></p>\n\n")
	}
}

func renderMermaid(item DiagramArtifact) string {
	var b strings.Builder
	if strings.TrimSpace(item.Title) != "" {
		b.WriteString("---\n")
		b.WriteString("title: ")
		b.WriteString(strconv.Quote(strings.TrimSpace(item.Title)))
		b.WriteString("\n---\n")
	}
	b.WriteString(strings.TrimRight(item.Mermaid, "\n"))
	b.WriteString("\n")
	return b.String()
}

func descriptionParagraphs(description string) []string {
	var paragraphs []string
	var lines []string
	for _, line := range strings.Split(description, "\n") {
		if strings.TrimSpace(line) == "" {
			if paragraph := normalizeParagraph(lines); paragraph != "" {
				paragraphs = append(paragraphs, paragraph)
			}
			lines = nil
			continue
		}
		lines = append(lines, line)
	}
	if paragraph := normalizeParagraph(lines); paragraph != "" {
		paragraphs = append(paragraphs, paragraph)
	}
	return paragraphs
}

func normalizeParagraph(lines []string) string {
	return strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
}

func writeDeepDives(b *strings.Builder, item DeepDivesArtifact) {
	if len(item.DeepDives) == 0 {
		return
	}
	writeHeading(b, "Potential Deep Dives")
	for _, dive := range item.DeepDives {
		writeBullet(b, dive.Title+": "+dive.Summary)
	}
	writeBlankLineIfPresent(b, len(item.DeepDives))
}

func writeReview(b *strings.Builder, review Review) {
	if len(review.Risks) == 0 && len(review.Gaps) == 0 && len(review.Assumptions) == 0 {
		return
	}
	writeHeading(b, "Design Review")
	writeLabeledBullets(b, "Risks", review.Risks)
	writeLabeledBullets(b, "Gaps", review.Gaps)
	writeLabeledBullets(b, "Assumptions", review.Assumptions)
}

func writeLabeledBullets(b *strings.Builder, label string, items []string) {
	if len(items) == 0 {
		return
	}
	writeParagraph(b, label)
	writeBullets(b, items)
}

func writeKeyDecisions(b *strings.Builder, decisions []KeyDecision) {
	writeHeading(b, "Key Decisions")
	for _, decision := range decisions {
		writeBullet(b, strings.TrimRight(decision.Decision, ".")+": "+decision.Rationale)
		if len(decision.Tradeoffs) == 0 {
			continue
		}
		b.WriteString("  Tradeoffs:\n")
		for _, tradeoff := range decision.Tradeoffs {
			b.WriteString("  - ")
			b.WriteString(tradeoff)
			b.WriteString("\n")
		}
	}
	writeBlankLineIfPresent(b, len(decisions))
}

func writeHeading(b *strings.Builder, heading string) {
	b.WriteString("## ")
	b.WriteString(heading)
	b.WriteString("\n\n")
}

func writeParagraph(b *strings.Builder, text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	b.WriteString(text)
	b.WriteString("\n\n")
}

func writeBullets(b *strings.Builder, items []string) {
	for _, item := range items {
		writeBullet(b, item)
	}
	writeBlankLineIfPresent(b, len(items))
}

func writeBlankLineIfPresent(b *strings.Builder, count int) {
	if count > 0 {
		b.WriteString("\n")
	}
}

func writeBullet(b *strings.Builder, text string) {
	b.WriteString("- ")
	b.WriteString(text)
	b.WriteString("\n")
}
