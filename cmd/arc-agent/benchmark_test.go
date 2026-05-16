//go:build dev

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

func TestBenchmarkEvaluateWritesScorecard(t *testing.T) {
	root := t.TempDir()
	copyBenchmarkWorkspace(t, filepath.Join(root, "designs", "youtube-core-video"))
	writeBenchmarkSkillOutput(t, filepath.Join(root, "benchmark", "skills", "anthropic-system-design", "youtube-core-video"))
	out := filepath.Join(root, "benchmark", "scorecard.json")

	output, err := executeBenchmarkForTest([]string{"evaluate", "--root", root, "--out", out, "--no-mermaid"})
	if err != nil {
		t.Fatalf("evaluating benchmark: %v\n%s", err, output)
	}
	if !strings.Contains(output, "scorecard: ") {
		t.Fatalf("output %q missing scorecard path", output)
	}

	var scorecard benchmarkScorecard
	readBenchmarkJSON(t, out, &scorecard)
	if len(scorecard.Prompts) != 2 {
		t.Fatalf("prompts = %d, want 2", len(scorecard.Prompts))
	}

	arcRun := findBenchmarkRun(t, scorecard, "arc-agent", "youtube-core-video")
	if !arcRun.Validation.Valid {
		t.Fatalf("arc-agent run should validate: %+v", arcRun.Validation)
	}
	if arcRun.Metrics.ArtifactCompleteness != 1 {
		t.Fatalf("artifact completeness = %v, want 1", arcRun.Metrics.ArtifactCompleteness)
	}
	if arcRun.Score.Total <= 0 {
		t.Fatalf("expected positive total score: %+v", arcRun.Score)
	}

	skillRun := findBenchmarkRun(t, scorecard, "anthropic-system-design", "youtube-core-video")
	if skillRun.Validation.Status != "skipped" {
		t.Fatalf("skill validation status = %q, want skipped", skillRun.Validation.Status)
	}
	if skillRun.Metrics.DesignWordCount == 0 {
		t.Fatalf("expected design word count for skill output")
	}
}

func TestBenchmarkEvaluateRejectsUnknownSubcommand(t *testing.T) {
	_, err := executeBenchmarkForTest([]string{"unknown"})
	if err == nil {
		t.Fatal("expected unknown subcommand error")
	}
}

func executeBenchmarkForTest(args []string) (string, error) {
	resetBenchmarkOptions()
	var output bytes.Buffer
	cmd := &cobra.Command{
		Use:   benchmarkCmd.Use,
		Short: benchmarkCmd.Short,
	}
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.AddCommand(newBenchmarkEvaluateCommand())
	cmd.SetArgs(args)
	err := cmd.Execute()
	return output.String(), err
}

func copyBenchmarkWorkspace(t *testing.T, target string) {
	t.Helper()

	source := filepath.Join("..", "..", "pkg", "arcagent", "testdata", "valid", "bitly")
	for _, artifact := range arcagent.SourceArtifacts {
		data, err := os.ReadFile(filepath.Join(source, artifact.Filename))
		if err != nil {
			t.Fatalf("reading fixture: %v", err)
		}
		writeBenchmarkFile(t, filepath.Join(target, artifact.Filename), string(data))
	}
	writeBenchmarkFile(t, filepath.Join(target, arcagent.MarkdownFilename), "# Design\n\nRequirements architecture API data model scale reliability trade-offs observability.\n")
	writeBenchmarkFile(t, filepath.Join(target, arcagent.MermaidFilename), "flowchart LR\n  Client --> API\n  API --> Store\n")
}

func writeBenchmarkSkillOutput(t *testing.T, target string) {
	t.Helper()

	writeBenchmarkFile(t, filepath.Join(target, arcagent.MarkdownFilename), "# Design\n\nFunctional requirements and non-functional requirements.\n\nArchitecture API data model scale reliability retries observability trade-offs.\n")
	writeBenchmarkFile(t, filepath.Join(target, arcagent.MermaidFilename), "flowchart LR\n  Client --> API\n  API --> Queue\n  Queue --> Worker\n")
	writeBenchmarkFile(t, filepath.Join(target, "SCORE_NOTES.md"), "Gaps, risks, and assumptions are tracked here.\n")
}

func writeBenchmarkFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing file: %v", err)
	}
}

func readBenchmarkJSON(t *testing.T, path string, target any) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading scorecard: %v", err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decoding scorecard: %v\n%s", err, data)
	}
}

func findBenchmarkRun(t *testing.T, scorecard benchmarkScorecard, system string, slug string) benchmarkRun {
	t.Helper()

	for _, run := range scorecard.Runs {
		if run.System == system && run.PromptSlug == slug {
			return run
		}
	}
	t.Fatalf("missing run for %s/%s: %+v", system, slug, scorecard.Runs)
	return benchmarkRun{}
}
