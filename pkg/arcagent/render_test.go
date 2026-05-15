package arcagent

import (
	"os"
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
