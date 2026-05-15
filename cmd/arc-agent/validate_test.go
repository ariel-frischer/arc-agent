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

func TestValidateCommandAcceptsValidFileAndDirectory(t *testing.T) {
	tests := map[string]struct {
		path string
		want string
	}{
		"valid file": {
			path: filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly", arcagent.RequirementsFilename),
			want: "valid",
		},
		"valid directory": {
			path: filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"),
			want: "valid",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			output, err := executeValidateForTest(tt.path)
			if err != nil {
				t.Fatalf("validating: %v", err)
			}
			if !strings.Contains(output, tt.want) {
				t.Fatalf("output %q missing %q", output, tt.want)
			}
		})
	}
}

func TestValidateCommandRejectsInvalidFileAndDirectory(t *testing.T) {
	tests := map[string]struct {
		path string
		want string
	}{
		"invalid file": {
			path: filepath.Join("..", "..", "pkg", "arcagent", "testdata", "invalid", "missing-required-field", arcagent.RequirementsFilename),
			want: "repair hint: Add problem",
		},
		"invalid directory": {
			path: filepath.Join("..", "..", "pkg", "arcagent", "testdata", "invalid", "missing-expected-file"),
			want: arcagent.EntitiesFilename,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			output, err := executeValidateForTest(tt.path)
			if err == nil {
				t.Fatalf("expected validation error")
			}
			if !strings.Contains(output, tt.want) {
				t.Fatalf("output %q missing %q", output, tt.want)
			}
		})
	}
}

func TestValidateCommandJSONReportsValidWorkspace(t *testing.T) {
	path := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	output, err := executeValidateForTestArgs([]string{"--json", path})
	if err != nil {
		t.Fatalf("validating with json: %v\n%s", err, output)
	}

	var report struct {
		Path    string                      `json:"path"`
		Valid   bool                        `json:"valid"`
		Results []arcagent.ValidationResult `json:"results"`
	}
	if err := json.Unmarshal([]byte(output), &report); err != nil {
		t.Fatalf("json output should decode: %v\n%s", err, output)
	}
	if report.Path != path {
		t.Fatalf("path = %q, want %q", report.Path, path)
	}
	if !report.Valid {
		t.Fatalf("valid = false, want true: %+v", report)
	}
	if len(report.Results) != 1 || report.Results[0].Status != arcagent.ValidationPass {
		t.Fatalf("unexpected results: %+v", report.Results)
	}
}

func TestValidateCommandJSONReportsInvalidWorkspace(t *testing.T) {
	path := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "invalid", "missing-expected-file")
	output, err := executeValidateForTestArgs([]string{"--json", path})
	if err == nil {
		t.Fatalf("expected invalid validation error")
	}

	var report struct {
		Path    string `json:"path"`
		Valid   bool   `json:"valid"`
		Results []struct {
			Status   string `json:"status"`
			Artifact string `json:"artifact,omitempty"`
			Path     string `json:"path,omitempty"`
			Rule     string `json:"rule,omitempty"`
			Field    string `json:"field,omitempty"`
			Expected string `json:"expected,omitempty"`
			Message  string `json:"message,omitempty"`
			Hint     string `json:"hint,omitempty"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(output), &report); err != nil {
		t.Fatalf("json output should decode: %v\n%s", err, output)
	}
	if report.Valid {
		t.Fatalf("valid = true, want false: %+v", report)
	}
	if len(report.Results) == 0 {
		t.Fatalf("expected validation results")
	}
	found := false
	for _, result := range report.Results {
		if result.Status == arcagent.ValidationFail &&
			result.Artifact == arcagent.EntitiesFilename &&
			result.Path == filepath.Join(path, arcagent.EntitiesFilename) &&
			result.Rule == "missing_file" &&
			strings.Contains(result.Expected, "workspace artifact file") &&
			strings.Contains(result.Hint, "Create 02-entities.yaml") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing structured failure for %s: %+v", arcagent.EntitiesFilename, report.Results)
	}
}

func TestValidateCommandNoMermaidSkipsMermaidCLIOnly(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := copyWorkspaceForValidateCommand(t, filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly"))
	writeValidateCommandFile(t, filepath.Join(dir, arcagent.DiagramFilename), `schema_version: "1.0"
title: Unknown Component Diagram
intent:
  purpose: Show the single core left-to-right architecture.
  constraints:
    - Keep one simple flowchart LR view.
description: |
  Shows a diagram that references a missing high-level design component.
mermaid: |
  flowchart LR
    Missing[Missing Component]
    Client -->|5 Request redirect /{code}| LB
referenced_components:
  - Missing Component
`)

	output, err := executeValidateForTestArgs([]string{"--no-mermaid", dir})
	if err == nil {
		t.Fatalf("expected validation error")
	}
	if !strings.Contains(output, "unknown_reference") {
		t.Fatalf("output %q missing reference validation failure", output)
	}
	if strings.Contains(output, "mermaid_validator") || strings.Contains(output, "mermaid_syntax") {
		t.Fatalf("output %q should not contain Mermaid CLI validation failures", output)
	}
}

func TestValidateCommandRejectsNonexistentPath(t *testing.T) {
	output, err := executeValidateForTest(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatalf("expected missing path error")
	}
	if !strings.Contains(output, "does not exist") {
		t.Fatalf("output %q missing not found detail", output)
	}
}

func TestValidateCommandRequiresOnePath(t *testing.T) {
	if err := validateCmd.Args(&cobra.Command{}, nil); err == nil {
		t.Fatalf("expected arg validation error")
	}
}

func executeValidateForTest(path string) (string, error) {
	return executeValidateForTestArgs([]string{path})
}

func executeValidateForTestArgs(args []string) (string, error) {
	var output bytes.Buffer
	cmd := &cobra.Command{
		Use:  validateCmd.Use,
		Args: validateCmd.Args,
		RunE: runValidate,
	}
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.Flags().AddFlagSet(validateCmd.Flags())
	cmd.SetArgs(args)
	err := cmd.Execute()
	return output.String(), err
}

func copyWorkspaceForValidateCommand(t *testing.T, source string) string {
	t.Helper()

	dir := t.TempDir()
	for _, artifact := range arcagent.SourceArtifacts {
		writeValidateCommandFile(t, filepath.Join(dir, artifact.Filename), readValidateCommandFile(t, filepath.Join(source, artifact.Filename)))
	}
	return dir
}

func readValidateCommandFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}
	return string(data)
}

func writeValidateCommandFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing file: %v", err)
	}
}
