package arcagent

import (
	"context"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const mermaidRenderTimeout = 30 * time.Second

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
	ctx, cancel := context.WithTimeout(context.Background(), mermaidRenderTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "mmdc", "-q", "-i", input, "-o", output).CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("rendering %s: mmdc timed out after %s", filename, mermaidRenderTimeout)
	}
	if err != nil {
		message := strings.TrimSpace(string(out))
		if message == "" {
			message = err.Error()
		}
		return fmt.Errorf("rendering %s: %s", filename, message)
	}
	return nil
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
