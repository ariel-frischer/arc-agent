package main

import (
	"bytes"
	"encoding/json"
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
		"excalidraw": {
			format:   "excalidraw",
			filename: arcagent.ExcalidrawFilename,
			want:     `"type": "excalidraw"`,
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

func TestRenderCommandSupportsCommaSeparatedFormats(t *testing.T) {
	dir := copyCLIWorkspace(t)

	output, err := executeRenderForTest(dir, "markdown,mermaid,excalidraw")
	if err != nil {
		t.Fatalf("rendering comma-separated formats: %v\n%s", err, output)
	}

	assertFileContains(t, filepath.Join(dir, arcagent.MarkdownFilename), "## Key Decisions")
	assertFileContains(t, filepath.Join(dir, arcagent.MermaidFilename), "flowchart LR")
	assertFileContains(t, filepath.Join(dir, arcagent.ExcalidrawFilename), `"source": "arc-agent"`)
}

func TestRenderCommandUsesConfiguredDefaultFormats(t *testing.T) {
	dir := copyCLIWorkspace(t)
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte("render_formats:\n  - mermaid\n  - excalidraw\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	configPathOverride = configPath
	t.Cleanup(func() { configPathOverride = "" })

	output, err := executeRenderForTest(dir, "")
	if err != nil {
		t.Fatalf("rendering configured default formats: %v\n%s", err, output)
	}

	assertFileMissing(t, filepath.Join(dir, arcagent.MarkdownFilename))
	assertFileContains(t, filepath.Join(dir, arcagent.MermaidFilename), "flowchart LR")
	assertFileContains(t, filepath.Join(dir, arcagent.ExcalidrawFilename), `"source": "arc-agent"`)
}

func TestRenderCommandUsesConfiguredExcalidrawTheme(t *testing.T) {
	dir := copyCLIWorkspace(t)
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte("excalidraw_theme: dark\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	configPathOverride = configPath
	t.Cleanup(func() { configPathOverride = "" })

	output, err := executeRenderForTest(dir, "excalidraw")
	if err != nil {
		t.Fatalf("rendering configured excalidraw theme: %v\n%s", err, output)
	}

	assertFileContains(t, filepath.Join(dir, arcagent.ExcalidrawFilename), `"theme": "dark"`)
	assertFileContains(t, filepath.Join(dir, arcagent.ExcalidrawFilename), `"viewBackgroundColor": "#1e1e2e"`)
}

func TestRenderCommandExcalidrawThemeFlagOverridesConfig(t *testing.T) {
	dir := copyCLIWorkspace(t)
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte("excalidraw_theme: light\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	configPathOverride = configPath
	t.Cleanup(func() { configPathOverride = "" })

	output, err := executeRenderCommandForTest([]string{"--format", "excalidraw", "--excalidraw-theme", "dark", dir})
	if err != nil {
		t.Fatalf("rendering flag excalidraw theme: %v\n%s", err, output)
	}

	assertFileContains(t, filepath.Join(dir, arcagent.ExcalidrawFilename), `"theme": "dark"`)
}

func TestRenderCommandUsesExcalirenderForExcalidrawImageFormats(t *testing.T) {
	dir := copyCLIWorkspace(t)
	command := fakeCLIExcalirender(t)

	output, err := executeRenderCommandForTest([]string{
		"--format", "excalidraw-png",
		"--excalidraw-export-command", command,
		"--excalidraw-export-scale", "3",
		dir,
	})
	if err != nil {
		t.Fatalf("rendering excalidraw png: %v\n%s", err, output)
	}

	assertFileContains(t, filepath.Join(dir, arcagent.ExcalidrawPNGFilename), "scale=3")
}

func TestRenderCommandCanDisableExcalidrawImageExporter(t *testing.T) {
	dir := copyCLIWorkspace(t)

	output, err := executeRenderCommandForTest([]string{
		"--format", "excalidraw-png",
		"--excalidraw-exporter", "none",
		dir,
	})
	if err == nil {
		t.Fatal("expected disabled exporter error")
	}
	if !strings.Contains(output, "excalidraw image export is disabled") {
		t.Fatalf("output %q missing disabled exporter guidance", output)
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

func TestRenderCommandJSONReportsRenderedOutputs(t *testing.T) {
	dir := copyCLIWorkspace(t)

	output, err := executeRenderCommandForTest([]string{"--json", "--format", "all", dir})
	if err != nil {
		t.Fatalf("rendering with json: %v\n%s", err, output)
	}

	var outcome struct {
		Workspace string   `json:"workspace"`
		Format    string   `json:"format"`
		Rendered  []string `json:"rendered"`
	}
	if err := json.Unmarshal([]byte(output), &outcome); err != nil {
		t.Fatalf("json output should decode: %v\n%s", err, output)
	}
	if outcome.Workspace != dir {
		t.Fatalf("workspace = %q, want %q", outcome.Workspace, dir)
	}
	if outcome.Format != "all" {
		t.Fatalf("format = %q, want all", outcome.Format)
	}
	want := []string{arcagent.MarkdownFilename, arcagent.MermaidFilename}
	if strings.Join(outcome.Rendered, ",") != strings.Join(want, ",") {
		t.Fatalf("rendered = %v, want %v", outcome.Rendered, want)
	}
}

func TestRenderCommandRejectsInvalidFormat(t *testing.T) {
	dir := copyCLIWorkspace(t)

	output, err := executeRenderForTest(dir, "pdf")
	if err == nil {
		t.Fatal("expected invalid format error")
	}
	if !strings.Contains(output, "format must be markdown, mermaid, svg, png, excalidraw, excalidraw-svg, excalidraw-png, all, or a comma list") {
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

func executeRenderCommandForTest(args []string) (string, error) {
	var output bytes.Buffer
	cmd := &cobra.Command{
		Use:  renderCmd.Use,
		Args: renderCmd.Args,
		RunE: func(cmd *cobra.Command, args []string) error {
			format, _ := cmd.Flags().GetString("format")
			return runRender(cmd, args, format)
		},
	}
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.Flags().AddFlagSet(renderCmd.Flags())
	cmd.SetArgs(args)
	err := cmd.Execute()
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

func fakeCLIExcalirender(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "excalirender")
	script := `#!/bin/sh
out=""
scale=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o)
      shift
      out="$1"
      ;;
    -s)
      shift
      scale="$1"
      ;;
  esac
  shift
done
printf 'scale=%s\n' "$scale" > "$out"
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("writing fake excalirender: %v", err)
	}
	return path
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
