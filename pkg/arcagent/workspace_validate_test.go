package arcagent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateWorkspaceAcceptsValidWorkspace(t *testing.T) {
	for i := 0; i < 2; i++ {
		report, err := ValidateWorkspace(filepath.Join("testdata", "valid", "bitly"))
		if err != nil {
			t.Fatalf("validating workspace: %v", err)
		}
		if !report.Valid() {
			t.Fatalf("expected valid workspace, got %#v", report.Results)
		}
	}
}

func TestValidateWorkspaceRequiresExpectedFiles(t *testing.T) {
	useFakeMMDC(t, 0, "")
	report, err := ValidateWorkspace(filepath.Join("testdata", "invalid", "missing-expected-file"))
	if err != nil {
		t.Fatalf("validating workspace: %v", err)
	}

	assertInvalidResult(t, report, EntitiesFilename, "missing_file", "02-entities.yaml")
}

func TestValidateWorkspaceValidatesManifestStageOrderAndState(t *testing.T) {
	useFakeMMDC(t, 0, "")
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	writeFile(t, filepath.Join(dir, ManifestFilename), `prompt: Design a URL shortener like Bitly
slug: bitly
created: 2026-05-14T20:00:00Z
tool_version: 0.0.0-test
agent:
  preset: opencode
  model: opencode/minimax-m2.5-free
  max_steps: 50
stages:
  - name: manifest
    status: complete
    artifact: arc.yaml
  - name: entities
    status: complete
    artifact: 02-entities.yaml
  - name: requirements
    status: complete
    artifact: 01-requirements.yaml
  - name: api
    status: failed
    artifact: 03-api.yaml
  - name: high-level-design
    status: complete
    artifact: 04-high-level-design.yaml
  - name: deep-dives
    status: complete
    artifact: 05-deep-dives.yaml
  - name: diagram
    status: complete
    artifact: 06-diagram.yaml
`)

	report, err := ValidateWorkspace(dir)
	if err != nil {
		t.Fatalf("validating workspace: %v", err)
	}

	assertInvalidResult(t, report, ManifestFilename, "stage_order", "requirements")
	assertInvalidResult(t, report, ManifestFilename, "stage_status", "api")
}

func TestValidateWorkspaceRejectsUnknownRequirementReferences(t *testing.T) {
	useFakeMMDC(t, 0, "")
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	design := readFile(t, filepath.Join(dir, HighLevelDesignFilename))
	writeFile(t, filepath.Join(dir, HighLevelDesignFilename), strings.Replace(design, "requirement_id: FR-001", "requirement_id: FR-999", 1))

	report, err := ValidateWorkspace(dir)
	if err != nil {
		t.Fatalf("validating workspace: %v", err)
	}

	assertInvalidResult(t, report, HighLevelDesignFilename, "unknown_reference", "FR-999")
	assertInvalidDiagnostic(t, report, HighLevelDesignFilename, "unknown_reference", diagnosticExpectation{
		path:     filepath.Join(dir, HighLevelDesignFilename),
		field:    "solution_progression[0].requirement_id",
		expected: "known requirement id",
		hint:     "Use a requirement id from 01-requirements.yaml",
	})
}

func TestValidateWorkspaceRejectsUnknownEntityReferences(t *testing.T) {
	useFakeMMDC(t, 0, "")
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	writeFile(t, filepath.Join(dir, APIFilename), `schema_version: "1.0"
interface_style: REST
endpoint_groups:
  - name: Analytics
    requirement_ids: [FR-001]
    endpoints:
      - method: GET
        path: /v1/links/{short_code}/clicks
        description: List clicks.
        response: UnknownEntity
        status_codes: [200]
`)

	report, err := ValidateWorkspace(dir)
	if err != nil {
		t.Fatalf("validating workspace: %v", err)
	}

	assertInvalidResult(t, report, APIFilename, "unknown_reference", "UnknownEntity")
}

func TestValidateWorkspaceRejectsUnknownComponentReferences(t *testing.T) {
	useFakeMMDC(t, 0, "")
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	writeFile(t, filepath.Join(dir, DiagramFilename), `schema_version: "1.0"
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
referenced_components:
  - Missing Component
`)

	report, err := ValidateWorkspace(dir)
	if err != nil {
		t.Fatalf("validating workspace: %v", err)
	}

	assertInvalidResult(t, report, DiagramFilename, "unknown_reference", "Missing Component")
}

func TestValidateWorkspaceRejectsInvalidRenderedMermaidFile(t *testing.T) {
	useFakeMMDC(t, 1, "Parse error")
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, MermaidFilename), `flowchart LR
  Client -->|5 Request redirect /{code}| LB
  LB --> Broken Node
`)

	report := ValidationReport{}
	validateRenderedMermaid(dir, ValidationOptions{}, &report)

	assertInvalidResult(t, report, MermaidFilename, "mermaid_syntax", "Parse error")
}

func TestValidateWorkspaceWithOptionalMermaidValidatorStillChecksReferences(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	writeFile(t, filepath.Join(dir, DiagramFilename), `schema_version: "1.0"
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

	report, err := ValidateWorkspaceWithOptions(dir, ValidationOptions{
		MermaidValidation: MermaidValidationOptional,
	})
	if err != nil {
		t.Fatalf("validating workspace: %v", err)
	}

	assertInvalidResult(t, report, DiagramFilename, "unknown_reference", "Missing Component")
	assertNoInvalidRule(t, report, "mermaid_validator")
	assertNoInvalidRule(t, report, "mermaid_syntax")
}

func TestValidateWorkspaceAcceptsWorkspaceWithoutDeepDives(t *testing.T) {
	useFakeMMDC(t, 0, "")
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	if err := os.Remove(filepath.Join(dir, DeepDivesFilename)); err != nil {
		t.Fatalf("removing deep dives: %v", err)
	}
	manifest := readFile(t, filepath.Join(dir, ManifestFilename))
	manifest = strings.Replace(manifest, `  - name: deep-dives
    status: complete
    artifact: 05-deep-dives.yaml
    dependencies:
      - requirements
      - entities
      - api
      - high-level-design
    validation_result:
      status: pass
`, "", 1)
	manifest = strings.Replace(manifest, `      - deep-dives
`, "", 1)
	writeFile(t, filepath.Join(dir, ManifestFilename), manifest)

	report, err := ValidateWorkspace(dir)
	if err != nil {
		t.Fatalf("validating workspace: %v", err)
	}
	if !report.Valid() {
		t.Fatalf("expected workspace without deep dives to be valid, got %#v", report.Results)
	}
}

func TestValidateWorkspaceSourcesIgnoresStaleRenderedMermaidFile(t *testing.T) {
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	writeFile(t, filepath.Join(dir, MermaidFilename), `flowchart LR
  Client -->|5 Request redirect /{code}| LB
  LB --> Redirect Service
`)

	report, err := ValidateWorkspaceSources(dir)
	if err != nil {
		t.Fatalf("validating workspace sources: %v", err)
	}
	if !report.Valid() {
		t.Fatalf("expected source workspace to be valid, got %#v", report.Results)
	}
}

func copyWorkspace(t *testing.T, source string) string {
	t.Helper()

	dir := t.TempDir()
	for _, artifact := range SourceArtifacts {
		copyFile(t, filepath.Join(source, artifact.Filename), filepath.Join(dir, artifact.Filename))
	}
	return dir
}

func copyFile(t *testing.T, source string, destination string) {
	t.Helper()

	writeFile(t, destination, readFile(t, source))
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}
	return string(data)
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing file: %v", err)
	}
}
