package arcagent

import (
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
	report, err := ValidateFile(filepath.Join("testdata", "invalid", "missing-required-field", RequirementsFilename))
	if err != nil {
		t.Fatalf("validating file: %v", err)
	}

	assertInvalidResult(t, report, RequirementsFilename, "required", "problem")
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
	assertInvalidResult(t, report, APIFilename, "enum", "method")
	assertInvalidResult(t, report, APIFilename, "http_status", "99")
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
	path := writeTestArtifact(t, DiagramFilename, `schema_version: "1.0"
title: URL Shortener Architecture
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

func assertNoInvalidRule(t *testing.T, report ValidationReport, rule string) {
	t.Helper()

	for _, result := range report.Results {
		if result.Status == ValidationFail && result.Rule == rule {
			t.Fatalf("unexpected %s failure in %#v", rule, report.Results)
		}
	}
}
