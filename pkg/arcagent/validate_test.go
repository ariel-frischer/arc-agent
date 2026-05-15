package arcagent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateFileAcceptsValidMVPArtifacts(t *testing.T) {
	tests := map[string]struct {
		path string
	}{
		"manifest":          {path: ManifestFilename},
		"requirements":      {path: RequirementsFilename},
		"entities":          {path: EntitiesFilename},
		"api":               {path: APIFilename},
		"high-level design": {path: HighLevelDesignFilename},
		"deep dives":        {path: DeepDivesFilename},
		"diagram":           {path: DiagramFilename},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			report, err := ValidateFile(filepath.Join("testdata", "valid", "bitly", tt.path))
			if err != nil {
				t.Fatalf("validating file: %v", err)
			}
			if !report.Valid() {
				t.Fatalf("expected valid report, got %#v", report.Results)
			}
		})
	}
}

func TestValidateFileReportsSchemaFailures(t *testing.T) {
	path := filepath.Join("testdata", "invalid", "missing-required-field", RequirementsFilename)
	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, RequirementsFilename, "required", "problem")
	assertInvalidDiagnostic(t, report, RequirementsFilename, "required", diagnosticExpectation{
		path:     path,
		field:    "problem",
		expected: "non-empty string",
		hint:     "Add problem",
	})
}

func TestValidateFileRejectsInvalidEnums(t *testing.T) {
	path := writeTestArtifact(t, APIFilename, `schema_version: "1.0"
interface_style: SOAP
endpoint_groups:
  - name: Links
    requirement_ids: [FR-001]
    endpoints:
      - method: FETCH
        path: /v1/links
        description: Create a link.
        response: ShortURL
        status_codes: [99]
`)

	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, APIFilename, "enum", "interface_style")
	assertInvalidDiagnostic(t, report, APIFilename, "enum", diagnosticExpectation{
		path:     path,
		field:    "interface_style",
		expected: "one of REST, GraphQL, gRPC",
		hint:     "Use one of REST, GraphQL, or gRPC",
	})
	assertInvalidResult(t, report, APIFilename, "enum", "method")
	assertInvalidResult(t, report, APIFilename, "http_status", "99")
}

func TestValidateFileRejectsHighLevelDesignWithoutReasoningFields(t *testing.T) {
	path := writeTestArtifact(t, HighLevelDesignFilename, `schema_version: "1.0"
components:
  - name: Link API
    description: Handles link creation.
    responsibilities:
      - Validate requests.
data_stores:
  - name: Link Store
    type: key-value store
    description: Stores mappings.
request_flows:
  - name: Create link
    steps:
      - Client calls Link API.
solution_progression:
  - requirement_id: FR-001
    bad:
      summary: Single database.
    good:
      summary: Replicated storage.
    great:
      summary: Regional writes.
summary: One paragraph design summary.
key_decisions:
  - rationale: Cache lowers redirect latency.
`)

	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, HighLevelDesignFilename, "required", "components[0].rationale")
	assertInvalidResult(t, report, HighLevelDesignFilename, "count", "components[0].operational_concerns")
	assertInvalidResult(t, report, HighLevelDesignFilename, "count", "bad.tradeoffs")
	assertInvalidResult(t, report, HighLevelDesignFilename, "required", "key_decisions[0].decision")
}

func TestValidateFileRejectsDeepDivesWithoutReview(t *testing.T) {
	path := writeTestArtifact(t, DeepDivesFilename, `schema_version: "1.0"
deep_dives:
  - id: DD-001
    title: Redirect latency
    addresses: [NFR-001]
    summary: Keep caches warm.
    risks:
      - Cold cache reads are slow.
    mitigations:
      - Warm hot mappings.
`)

	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, DeepDivesFilename, "count", "review.risks")
	assertInvalidResult(t, report, DeepDivesFilename, "count", "review.gaps")
	assertInvalidResult(t, report, DeepDivesFilename, "count", "review.assumptions")
}

func TestValidateFileRejectsDiagramWithoutIntentAndLeftToRightCoreFlow(t *testing.T) {
	path := writeTestArtifact(t, DiagramFilename, `schema_version: "1.0"
title: URL Shortener Architecture
description: |
  Shows the write path and redirect path.
mermaid: |
  %%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
  flowchart TD
    User[User] --> API[API]
referenced_components:
  - API Gateway
`)

	report, err := ValidateFileWithOptions(path, ValidationOptions{
		MermaidValidation: MermaidValidationOptional,
	})
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, DiagramFilename, "required", "intent.purpose")
	assertInvalidResult(t, report, DiagramFilename, "count", "intent.constraints")
	assertInvalidResult(t, report, DiagramFilename, "diagram_direction", "flowchart LR")
}

func TestValidateFileRejectsDuplicateIdentifiers(t *testing.T) {
	path := writeTestArtifact(t, RequirementsFilename, `schema_version: "1.0"
problem: Design a URL shortener.
functional_requirements:
  - id: FR-001
    description: Create short links.
  - id: FR-001
    description: Resolve short links.
non_functional_requirements:
  - id: NFR-001
    category: latency
    description: Redirects are fast.
    measurable_target: p95 under 100 ms
cap_choice:
  choice: AP
  rationale: Redirect availability matters most.
latency_targets:
  - operation: redirect
    target: p95 under 100 ms
throughput: 100 million redirects per day.
scalability: Scale horizontally.
durability: Replicate mappings.
out_of_scope: [billing]
assumptions: [aliases are unique]
`)

	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, RequirementsFilename, "unique_id", "FR-001")
}

func TestValidateFileRejectsNonNumericLatencyTargets(t *testing.T) {
	path := writeTestArtifact(t, RequirementsFilename, `schema_version: "1.0"
problem: Design a URL shortener.
functional_requirements:
  - id: FR-001
    description: Create short links.
non_functional_requirements:
  - id: NFR-001
    category: latency
    description: Redirects are fast.
    measurable_target: p95 under one hundred ms
cap_choice:
  choice: AP
  rationale: Redirect availability matters most.
latency_targets:
  - operation: redirect
    target: p95 under fast
throughput: 100 million redirects per day.
scalability: Scale horizontally.
durability: Replicate mappings.
out_of_scope: [billing]
assumptions: [aliases are unique]
`)

	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, RequirementsFilename, "numeric_latency", "latency_targets[0].target")
	assertInvalidResult(t, report, RequirementsFilename, "numeric_latency", "measurable_target")
}

func TestValidateFileReportsYAMLSyntaxFailures(t *testing.T) {
	path := writeTestArtifact(t, RequirementsFilename, `schema_version: "1.0"
problem: "broken
`)
	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, RequirementsFilename, "yaml_syntax", "cannot parse")
}

func TestValidateFileRejectsInvalidMermaidSyntax(t *testing.T) {
	useFakeMMDC(t, 1, "Parse error")
	path := writeTestArtifact(t, DiagramFilename, `schema_version: "1.0"
title: URL Shortener Architecture
intent:
  purpose: Show an invalid Mermaid diagram.
  constraints:
    - Keep this fixture intentionally invalid.
description: |
  Shows the write path, redirect path, and asynchronous analytics path.
mermaid: |
  flowchart LR
    Client -->|5 Request redirect /{code}| LB
    LB --> Redirect Service
referenced_components:
  - Redirect Service
`)

	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, DiagramFilename, "mermaid_syntax", "Parse error")
}

func TestValidateFileRejectsDiagramWithoutPresentationMetadata(t *testing.T) {
	path := writeTestArtifact(t, DiagramFilename, `schema_version: "1.0"
mermaid: |
  %%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
  flowchart LR
    User[User] --> API[API]
referenced_components:
  - API Gateway
`)

	report, err := ValidateFileWithOptions(path, ValidationOptions{
		MermaidValidation: MermaidValidationOptional,
	})
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, DiagramFilename, "required", "title")
	assertInvalidResult(t, report, DiagramFilename, "required", "description")
}

func TestValidateFileRejectsDiagramDescriptionOverFiveParagraphs(t *testing.T) {
	path := writeTestArtifact(t, DiagramFilename, `schema_version: "1.0"
title: URL Shortener Architecture
description: |
  Paragraph one.

  Paragraph two.

  Paragraph three.

  Paragraph four.

  Paragraph five.

  Paragraph six.
mermaid: |
  %%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
  flowchart LR
    User[User] --> API[API]
referenced_components:
  - API Gateway
`)

	report, err := ValidateFileWithOptions(path, ValidationOptions{
		MermaidValidation: MermaidValidationOptional,
	})
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, DiagramFilename, "max_count", "description paragraphs")
}

func TestValidateFileReportsMissingMermaidValidatorByDefault(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	path := writeTestArtifact(t, MermaidFilename, `flowchart LR
  User[User] --> API[API]
`)

	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, MermaidFilename, "mermaid_validator", "mmdc not found")
}

func TestValidateFileWithOptionalMermaidValidatorSkipsCLIParse(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	path := writeTestArtifact(t, MermaidFilename, `flowchart LR
  Client -->|5 Request redirect /{code}| LB
  LB --> Redirect Service
`)

	report, err := ValidateFileWithOptions(path, ValidationOptions{
		MermaidValidation: MermaidValidationOptional,
	})
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}
	if !report.Valid() {
		t.Fatalf("expected optional Mermaid validation to skip CLI parse, got %#v", report.Results)
	}
}

func TestValidateFileRejectsInvalidMermaidFile(t *testing.T) {
	useFakeMMDC(t, 1, "Parse error")
	path := writeTestArtifact(t, MermaidFilename, `flowchart LR
  Client -->|5 Request redirect /{code}| LB
  LB --> Redirect Service
`)

	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, MermaidFilename, "mermaid_syntax", "Parse error")
}

func TestValidateFileAcceptsArbitraryMermaidFile(t *testing.T) {
	useFakeMMDC(t, 0, "")
	path := writeTestArtifact(t, "portable.mmd", `%%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
flowchart LR
  User[User] --> API[API]
`)

	report, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}
	if !report.Valid() {
		t.Fatalf("expected valid Mermaid file, got %#v", report.Results)
	}
}

func writeTestArtifact(t *testing.T, name string, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing test artifact: %v", err)
	}

	return path
}

func useFakeMMDC(t *testing.T, exitCode int, message string) {
	t.Helper()

	dir := t.TempDir()
	script := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' %q\nexit %d\n", message, exitCode)
	path := filepath.Join(dir, "mmdc")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("writing fake mmdc: %v", err)
	}
	t.Setenv("PATH", dir)
}

func assertInvalidResult(t *testing.T, report ValidationReport, artifact string, rule string, messagePart string) {
	t.Helper()

	if report.Valid() {
		t.Fatalf("expected invalid report")
	}

	for _, result := range report.Results {
		if result.Status != "fail" {
			continue
		}
		if result.Artifact != artifact || result.Rule != rule {
			continue
		}
		if strings.Contains(result.Message, messagePart) {
			return
		}
	}

	t.Fatalf("missing failure artifact=%q rule=%q message containing %q in %#v", artifact, rule, messagePart, report.Results)
}

type diagnosticExpectation struct {
	path     string
	field    string
	expected string
	hint     string
}

func assertInvalidDiagnostic(t *testing.T, report ValidationReport, artifact string, rule string, want diagnosticExpectation) {
	t.Helper()

	for _, result := range report.Results {
		if result.Status != ValidationFail || result.Artifact != artifact || result.Rule != rule {
			continue
		}
		if result.Path != want.path {
			t.Fatalf("path = %q, want %q in %#v", result.Path, want.path, report.Results)
		}
		if result.Field != want.field {
			t.Fatalf("field = %q, want %q in %#v", result.Field, want.field, report.Results)
		}
		if !strings.Contains(result.Expected, want.expected) {
			t.Fatalf("expected = %q, want containing %q in %#v", result.Expected, want.expected, report.Results)
		}
		if !strings.Contains(result.Hint, want.hint) {
			t.Fatalf("hint = %q, want containing %q in %#v", result.Hint, want.hint, report.Results)
		}
		if !strings.Contains(report.Error(), want.hint) {
			t.Fatalf("report error %q missing hint %q", report.Error(), want.hint)
		}
		return
	}

	t.Fatalf("missing diagnostic artifact=%q rule=%q in %#v", artifact, rule, report.Results)
}

func assertNoInvalidRule(t *testing.T, report ValidationReport, rule string) {
	t.Helper()

	for _, result := range report.Results {
		if result.Status == ValidationFail && result.Rule == rule {
			t.Fatalf("unexpected %s failure in %#v", rule, report.Results)
		}
	}
}
