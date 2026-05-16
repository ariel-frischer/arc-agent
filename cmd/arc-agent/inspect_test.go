package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
	"github.com/spf13/cobra"
)

func TestInspectCommandSummarizesCompleteWorkspace(t *testing.T) {
	dir := copyWorkspaceForInspectCommand(t, filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"))
	writeInspectCommandFile(t, filepath.Join(dir, arcagent.MarkdownFilename), "# Design\n")
	writeInspectCommandFile(t, filepath.Join(dir, arcagent.MermaidFilename), "flowchart LR\n  Client --> API\n")

	output, err := executeInspectForTestArgs([]string{dir})
	if err != nil {
		t.Fatalf("inspecting: %v\n%s", err, output)
	}

	for _, want := range []string{
		"workspace: " + dir,
		"manifest: 7 stages",
		"validation: valid",
		"rendered outputs:",
		"DESIGN.md: present",
		"diagram.mmd: present",
		"resume: complete (workspace already complete)",
		"next: workspace complete; no action needed",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("output missing %q:\n%s", want, output)
		}
	}
}

func TestInspectCommandJSONReportsFailedWorkspace(t *testing.T) {
	dir := copyWorkspaceForInspectCommand(t, filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"))
	if err := os.Remove(filepath.Join(dir, arcagent.APIFilename)); err != nil {
		t.Fatalf("removing api artifact: %v", err)
	}
	manifest := readInspectCommandFile(t, filepath.Join(dir, arcagent.ManifestFilename))
	manifest = strings.Replace(manifest, "  - name: api\n    status: complete", "  - name: api\n    status: failed", 1)
	writeInspectCommandFile(t, filepath.Join(dir, arcagent.ManifestFilename), manifest)

	output, err := executeInspectForTestArgs([]string{"--json", dir})
	if err != nil {
		t.Fatalf("inspect json should succeed for invalid workspace: %v\n%s", err, output)
	}

	var report struct {
		Workspace  string `json:"workspace"`
		Validation struct {
			Valid    bool `json:"valid"`
			Failures []struct {
				Artifact string `json:"artifact"`
				Rule     string `json:"rule"`
			} `json:"failures"`
		} `json:"validation"`
		Resume struct {
			Stage  string `json:"stage"`
			Reason string `json:"reason"`
		} `json:"resume"`
		NextAction string `json:"next_action"`
	}
	if err := json.Unmarshal([]byte(output), &report); err != nil {
		t.Fatalf("json output should decode: %v\n%s", err, output)
	}
	if report.Workspace != dir {
		t.Fatalf("workspace = %q, want %q", report.Workspace, dir)
	}
	if report.Validation.Valid {
		t.Fatalf("validation valid = true, want false")
	}
	if report.Resume.Stage != "api" || report.Resume.Reason != "failed status" {
		t.Fatalf("resume = %+v, want api failed status", report.Resume)
	}
	if !strings.Contains(report.NextAction, "--from-stage api") {
		t.Fatalf("next action = %q, want resume command", report.NextAction)
	}
}

func TestRootCommandIncludesInspectCommand(t *testing.T) {
	cmd, _, err := rootCmd.Find([]string{"inspect"})
	if err != nil {
		t.Fatalf("finding command: %v", err)
	}
	if cmd == nil {
		t.Fatalf("expected inspect command")
	}
}

func executeInspectForTestArgs(args []string) (string, error) {
	var output bytes.Buffer
	cmd := &cobra.Command{
		Use:  inspectCmd.Use,
		Args: inspectCmd.Args,
		RunE: runInspect,
	}
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.Flags().AddFlagSet(inspectCmd.Flags())
	cmd.SetArgs(args)
	err := cmd.Execute()
	return output.String(), err
}

func copyWorkspaceForInspectCommand(t *testing.T, source string) string {
	t.Helper()

	dir := t.TempDir()
	for _, artifact := range arcagent.SourceArtifacts {
		writeInspectCommandFile(t, filepath.Join(dir, artifact.Filename), readInspectCommandFile(t, filepath.Join(source, artifact.Filename)))
	}
	return dir
}

func readInspectCommandFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}
	return string(data)
}

func writeInspectCommandFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing file: %v", err)
	}
}
