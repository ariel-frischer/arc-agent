package arcagent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateWorkspaceArtifactReferencesRejectsAPIUnknownResponseBeforeLaterStages(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join("testdata", "valid", "bitly")
	copyTestArtifact(t, dir, source, RequirementsFilename)
	copyTestArtifact(t, dir, source, EntitiesFilename)
	writePartialTestArtifact(t, dir, APIFilename, `schema_version: "1.0"
interface_style: REST
endpoint_groups:
  - name: Search
    requirement_ids:
      - FR-001
    endpoints:
      - method: GET
        path: /v1/search
        description: Search catalog.
        response: SearchResultsPage
        status_codes:
          - 200
`)

	report, err := ValidateWorkspaceArtifactReferences(dir, APIFilename)
	if err != nil {
		t.Fatalf("validating API references: %v", err)
	}
	if report.Valid() {
		t.Fatal("expected unknown response reference")
	}
	if !strings.Contains(report.Error(), "SearchResultsPage") {
		t.Fatalf("error %q missing unknown response", report.Error())
	}
}

func copyTestArtifact(t *testing.T, dir string, source string, artifact string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(source, artifact))
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	writePartialTestArtifact(t, dir, artifact, string(data))
}

func writePartialTestArtifact(t *testing.T, dir string, artifact string, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, artifact), []byte(content), 0o600); err != nil {
		t.Fatalf("writing %s: %v", artifact, err)
	}
}
