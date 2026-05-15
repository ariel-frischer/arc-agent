package arcagent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectWorkspaceReportsCompleteWorkspaceWithRenderedOutputs(t *testing.T) {
	useFakeMMDC(t, 0, "")
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	writeFile(t, filepath.Join(dir, MarkdownFilename), "# Design\n")
	writeFile(t, filepath.Join(dir, MermaidFilename), "flowchart LR\n  Client --> API\n")

	report, err := InspectWorkspace(dir, InspectionOptions{})
	if err != nil {
		t.Fatalf("inspecting workspace: %v", err)
	}

	if report.Workspace != dir {
		t.Fatalf("workspace = %q, want %q", report.Workspace, dir)
	}
	if !report.Validation.Valid {
		t.Fatalf("validation valid = false, failures: %+v", report.Validation.Failures)
	}
	if report.Resume.Stage != "" || report.Resume.Reason != "workspace already complete" {
		t.Fatalf("resume = %+v, want complete", report.Resume)
	}
	if report.NextAction != "workspace complete; no action needed" {
		t.Fatalf("next action = %q", report.NextAction)
	}
	assertRenderedOutput(t, report.RenderedOutputs, MarkdownFilename, true)
	assertRenderedOutput(t, report.RenderedOutputs, MermaidFilename, true)
}

func TestInspectWorkspaceReportsFailedResumePointAndInvalidArtifacts(t *testing.T) {
	useFakeMMDC(t, 0, "")
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))
	if err := os.Remove(filepath.Join(dir, APIFilename)); err != nil {
		t.Fatalf("removing api artifact: %v", err)
	}
	manifest := readFile(t, filepath.Join(dir, ManifestFilename))
	manifest = strings.Replace(manifest, "  - name: api\n    status: complete", "  - name: api\n    status: failed", 1)
	writeFile(t, filepath.Join(dir, ManifestFilename), manifest)

	report, err := InspectWorkspace(dir, InspectionOptions{})
	if err != nil {
		t.Fatalf("inspecting workspace: %v", err)
	}

	if report.Validation.Valid {
		t.Fatalf("validation valid = true, want false")
	}
	if report.Resume.Stage != "api" || report.Resume.Reason != "failed status" {
		t.Fatalf("resume = %+v, want api failed status", report.Resume)
	}
	if report.NextAction != "fix 03-api.yaml, then run arc-agent new --out "+dir+" --from-stage api" {
		t.Fatalf("next action = %q", report.NextAction)
	}
	if len(report.Validation.Failures) == 0 {
		t.Fatalf("expected validation failures")
	}
	assertInspectionFailure(t, report.Validation.Failures, APIFilename, "missing_file")
}

func TestInspectWorkspaceOptionalMermaidValidationAppliesToResumeCheck(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := copyWorkspace(t, filepath.Join("testdata", "valid", "bitly"))

	report, err := InspectWorkspace(dir, InspectionOptions{
		ValidationOptions: ValidationOptions{MermaidValidation: MermaidValidationOptional},
	})
	if err != nil {
		t.Fatalf("inspecting workspace: %v", err)
	}

	if !report.Validation.Valid {
		t.Fatalf("validation valid = false, failures: %+v", report.Validation.Failures)
	}
	if report.Resume.Stage != "" {
		t.Fatalf("resume stage = %q, want complete; reason: %s", report.Resume.Stage, report.Resume.Reason)
	}
}

func assertRenderedOutput(t *testing.T, outputs []RenderedOutputStatus, filename string, present bool) {
	t.Helper()

	for _, output := range outputs {
		if output.Filename == filename {
			if output.Present != present {
				t.Fatalf("%s present = %v, want %v", filename, output.Present, present)
			}
			return
		}
	}
	t.Fatalf("missing rendered output %s in %+v", filename, outputs)
}

func assertInspectionFailure(t *testing.T, failures []ValidationResult, artifact string, rule string) {
	t.Helper()

	for _, failure := range failures {
		if failure.Artifact == artifact && failure.Rule == rule {
			return
		}
	}
	t.Fatalf("missing failure %s/%s in %+v", artifact, rule, failures)
}
