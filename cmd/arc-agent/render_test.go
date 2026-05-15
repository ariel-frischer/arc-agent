package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func TestRenderCommandSupportsExplicitFormats(t *testing.T) {
	tests := map[string]struct {
		format   string
		filename string
		want     string
	}{
		"markdown": {
			format:   "markdown",
			filename: arcagent.MarkdownFilename,
			want:     "## Understanding the Problem",
		},
		"mermaid": {
			format:   "mermaid",
			filename: arcagent.MermaidFilename,
			want:     "flowchart LR",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := copyCLIWorkspace(t)
			output, err := executeRenderForTest(dir, tt.format)
			if err != nil {
				t.Fatalf("rendering: %v\n%s", err, output)
			}
			assertFileContains(t, filepath.Join(dir, tt.filename), tt.want)
		})
	}
}

func TestRenderCommandDefaultFormatWritesMarkdownAndMermaid(t *testing.T) {
	dir := copyCLIWorkspace(t)

	output, err := executeRenderForTest(dir, "")
	if err != nil {
		t.Fatalf("rendering default format: %v\n%s", err, output)
	}

	assertFileContains(t, filepath.Join(dir, arcagent.MarkdownFilename), "## Key Decisions")
	assertFileContains(t, filepath.Join(dir, arcagent.MermaidFilename), "flowchart LR")
}

func TestRenderCommandRejectsInvalidFormat(t *testing.T) {
	dir := copyCLIWorkspace(t)

	output, err := executeRenderForTest(dir, "pdf")
	if err == nil {
		t.Fatal("expected invalid format error")
	}
	if !strings.Contains(output, "format must be markdown, mermaid, or all") {
		t.Fatalf("output %q missing format guidance", output)
	}
}

func TestRenderCommandRefusesInvalidWorkspaceWithoutWritingOutputs(t *testing.T) {
	dir := copyCLIWorkspace(t)
	if err := os.Remove(filepath.Join(dir, arcagent.EntitiesFilename)); err != nil {
		t.Fatalf("removing entity artifact: %v", err)
	}

	output, err := executeRenderForTest(dir, "")
	if err == nil {
		t.Fatal("expected invalid workspace error")
	}
	if !strings.Contains(output, arcagent.EntitiesFilename) {
		t.Fatalf("output %q missing validation detail", output)
	}
	assertFileMissing(t, filepath.Join(dir, arcagent.MarkdownFilename))
	assertFileMissing(t, filepath.Join(dir, arcagent.MermaidFilename))
}

func TestRenderCommandOverwritesStableOutputs(t *testing.T) {
	dir := copyCLIWorkspace(t)

	if _, err := executeRenderForTest(dir, "markdown"); err != nil {
		t.Fatalf("first render: %v", err)
	}
	first := readCLIFile(t, filepath.Join(dir, arcagent.MarkdownFilename))

	if _, err := executeRenderForTest(dir, "markdown"); err != nil {
		t.Fatalf("second render: %v", err)
	}
	second := readCLIFile(t, filepath.Join(dir, arcagent.MarkdownFilename))

	if first != second {
		t.Fatal("rendered markdown changed between unchanged renders")
	}
}

func executeRenderForTest(path string, format string) (string, error) {
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	err := runRender(cmd, []string{path}, format)
	return output.String(), err
}

func copyCLIWorkspace(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	for _, artifact := range arcagent.SourceArtifacts {
		writeCLIFile(t, filepath.Join(dir, artifact.Filename), readCLIFile(t, filepath.Join(source, artifact.Filename)))
	}
	return dir
}

func assertFileContains(t *testing.T, path string, want string) {
	t.Helper()

	content := readCLIFile(t, path)
	if !strings.Contains(content, want) {
		t.Fatalf("%s missing %q:\n%s", path, want, content)
	}
}

func assertFileMissing(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be missing, stat error: %v", path, err)
	}
}

func readCLIFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}
	return string(data)
}

func writeCLIFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating file parent: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing file: %v", err)
	}
}
