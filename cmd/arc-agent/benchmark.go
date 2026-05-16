//go:build dev

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
)

var benchmarkOptions = struct {
	root      string
	out       string
	noMermaid bool
}{}

var benchmarkCmd = &cobra.Command{
	Use:   "benchmark",
	Short: "Experimental fixed-output scorecard for maintainers",
}

func init() {
	benchmarkCmd.AddCommand(newBenchmarkEvaluateCommand())
}

func newBenchmarkEvaluateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "evaluate",
		Short: "Write an experimental scorecard for fixed benchmark outputs",
		Args:  cobra.NoArgs,
		RunE:  runBenchmarkEvaluate,
	}
	cmd.Flags().StringVar(&benchmarkOptions.root, "root", ".", "repo root containing designs/ and benchmark/ outputs")
	cmd.Flags().StringVar(&benchmarkOptions.out, "out", filepath.Join("benchmark", "scorecard.json"), "scorecard JSON path")
	cmd.Flags().BoolVar(&benchmarkOptions.noMermaid, "no-mermaid", false, "skip external Mermaid CLI validation")
	return cmd
}

func runBenchmarkEvaluate(cmd *cobra.Command, _ []string) error {
	root, err := filepath.Abs(benchmarkOptions.root)
	if err != nil {
		return fmt.Errorf("resolving benchmark root: %w", err)
	}
	scorecard := evaluateBenchmark(root, benchmarkOptions.noMermaid)
	out := benchmarkOptions.out
	if !filepath.IsAbs(out) {
		out = filepath.Join(root, out)
	}
	if err := writeBenchmarkScorecard(out, scorecard); err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "scorecard: %s\nruns: %d\n", out, len(scorecard.Runs))
	return err
}

type benchmarkPrompt struct {
	Slug   string `json:"slug"`
	Prompt string `json:"prompt"`
}

type benchmarkSystem struct {
	Name      string
	Kind      string
	Base      string
	Artifacts []string
}

type benchmarkScorecard struct {
	Root    string            `json:"root"`
	Prompts []benchmarkPrompt `json:"prompts"`
	Runs    []benchmarkRun    `json:"runs"`
}

type benchmarkRun struct {
	System     string              `json:"system"`
	PromptSlug string              `json:"prompt_slug"`
	Path       string              `json:"path"`
	Kind       string              `json:"kind"`
	Validation benchmarkValidation `json:"validation"`
	Metrics    benchmarkMetrics    `json:"metrics"`
	Score      benchmarkScore      `json:"score"`
}

type benchmarkValidation struct {
	Status  string   `json:"status"`
	Valid   bool     `json:"valid"`
	Tool    string   `json:"tool"`
	Errors  []string `json:"errors,omitempty"`
	Skipped string   `json:"skipped,omitempty"`
}

type benchmarkMetrics struct {
	ArtifactCompleteness float64            `json:"artifact_completeness"`
	PresentArtifacts     []string           `json:"present_artifacts"`
	MissingArtifacts     []string           `json:"missing_artifacts"`
	DesignWordCount      int                `json:"design_word_count"`
	MermaidLineCount     int                `json:"mermaid_line_count"`
	MermaidEdgeCount     int                `json:"mermaid_edge_count"`
	ScoreNotesWordCount  int                `json:"score_notes_word_count"`
	CoverageHits         map[string]int     `json:"coverage_hits"`
	DimensionScores      map[string]float64 `json:"dimension_scores"`
}

type benchmarkScore struct {
	Total      float64            `json:"total"`
	Max        float64            `json:"max"`
	Dimensions map[string]float64 `json:"dimensions"`
}

var fixedBenchmarkPrompts = []benchmarkPrompt{
	{
		Slug:   "youtube-core-video",
		Prompt: "Design YouTube core video platform: upload, transcoding, metadata search, playback delivery, and CDN cache behavior. Exclude recommendations, comments, live streaming, monetization, and creator analytics.",
	},
	{
		Slug:   "notifications",
		Prompt: "Design a multi-channel notification system: event ingestion, user preferences, fanout, delivery retries, digests, and observability for email, push, and SMS. Exclude marketing campaign authoring and analytics dashboards.",
	},
}

var fixedBenchmarkSystems = []benchmarkSystem{
	{
		Name: "arc-agent",
		Kind: "arc-agent-workspace",
		Base: "designs",
		Artifacts: []string{
			arcagent.ManifestFilename,
			arcagent.RequirementsFilename,
			arcagent.EntitiesFilename,
			arcagent.APIFilename,
			arcagent.HighLevelDesignFilename,
			arcagent.DeepDivesFilename,
			arcagent.DiagramFilename,
			arcagent.MarkdownFilename,
			arcagent.MermaidFilename,
		},
	},
	{
		Name:      "anthropic-system-design",
		Kind:      "skill-output",
		Base:      filepath.Join("benchmark", "skills", "anthropic-system-design"),
		Artifacts: skillBenchmarkArtifacts(),
	},
	{
		Name:      "softaworks-mermaid",
		Kind:      "skill-output",
		Base:      filepath.Join("benchmark", "skills", "softaworks-mermaid"),
		Artifacts: skillBenchmarkArtifacts(),
	},
	{
		Name:      "aj-geddes-architecture-diagrams",
		Kind:      "skill-output",
		Base:      filepath.Join("benchmark", "skills", "aj-geddes-architecture-diagrams"),
		Artifacts: skillBenchmarkArtifacts(),
	},
}

var coverageTerms = map[string][]string{
	"scope":             {"exclude", "out of scope", "scope", "assumption"},
	"requirements":      {"requirement", "functional", "non-functional", "constraint", "assumption"},
	"architecture":      {"architecture", "service", "component", "data flow", "storage"},
	"api_data":          {"api", "endpoint", "schema", "entity", "data model"},
	"scale_reliability": {"scale", "reliability", "retry", "backpressure", "observability", "failure"},
	"tradeoffs":         {"trade-off", "tradeoff", "alternative", "consequence", "decision"},
}

var mermaidEdgePattern = regexp.MustCompile(`[-.=]+>`)

func skillBenchmarkArtifacts() []string {
	return []string{arcagent.MarkdownFilename, arcagent.MermaidFilename, "SCORE_NOTES.md"}
}

func evaluateBenchmark(root string, noMermaid bool) benchmarkScorecard {
	runs := make([]benchmarkRun, 0, len(fixedBenchmarkPrompts)*len(fixedBenchmarkSystems))
	for _, prompt := range fixedBenchmarkPrompts {
		for _, system := range fixedBenchmarkSystems {
			runs = append(runs, evaluateBenchmarkRun(root, prompt, system, noMermaid))
		}
	}
	sort.Slice(runs, func(i, j int) bool {
		if runs[i].PromptSlug == runs[j].PromptSlug {
			return runs[i].System < runs[j].System
		}
		return runs[i].PromptSlug < runs[j].PromptSlug
	})
	return benchmarkScorecard{
		Root:    root,
		Prompts: fixedBenchmarkPrompts,
		Runs:    runs,
	}
}

func evaluateBenchmarkRun(root string, prompt benchmarkPrompt, system benchmarkSystem, noMermaid bool) benchmarkRun {
	path := filepath.Join(root, system.Base, prompt.Slug)
	metrics := benchmarkMetricsForPath(path, system.Artifacts)
	validation := validateBenchmarkOutput(path, system, noMermaid)
	score := scoreBenchmarkRun(metrics, validation)
	return benchmarkRun{
		System:     system.Name,
		PromptSlug: prompt.Slug,
		Path:       path,
		Kind:       system.Kind,
		Validation: validation,
		Metrics:    metrics,
		Score:      score,
	}
}

func benchmarkMetricsForPath(path string, expected []string) benchmarkMetrics {
	present := make([]string, 0, len(expected))
	missing := make([]string, 0, len(expected))
	for _, artifact := range expected {
		if _, err := os.Stat(filepath.Join(path, artifact)); err == nil {
			present = append(present, artifact)
		} else {
			missing = append(missing, artifact)
		}
	}

	design := readBenchmarkText(filepath.Join(path, arcagent.MarkdownFilename))
	mermaid := readBenchmarkText(filepath.Join(path, arcagent.MermaidFilename))
	notes := readBenchmarkText(filepath.Join(path, "SCORE_NOTES.md"))
	allText := strings.Join([]string{
		design,
		notes,
		readBenchmarkText(filepath.Join(path, arcagent.RequirementsFilename)),
		readBenchmarkText(filepath.Join(path, arcagent.EntitiesFilename)),
		readBenchmarkText(filepath.Join(path, arcagent.APIFilename)),
		readBenchmarkText(filepath.Join(path, arcagent.HighLevelDesignFilename)),
		readBenchmarkText(filepath.Join(path, arcagent.DeepDivesFilename)),
	}, "\n")

	hits := coverageHits(allText)
	dimensions := dimensionScores(hits, mermaid, float64(len(present))/float64(len(expected)))
	return benchmarkMetrics{
		ArtifactCompleteness: roundOne(float64(len(present)) / float64(len(expected))),
		PresentArtifacts:     present,
		MissingArtifacts:     missing,
		DesignWordCount:      wordCount(design),
		MermaidLineCount:     nonEmptyLineCount(mermaid),
		MermaidEdgeCount:     len(mermaidEdgePattern.FindAllString(mermaid, -1)),
		ScoreNotesWordCount:  wordCount(notes),
		CoverageHits:         hits,
		DimensionScores:      dimensions,
	}
}

func validateBenchmarkOutput(path string, system benchmarkSystem, noMermaid bool) benchmarkValidation {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return benchmarkValidation{Status: "missing", Tool: "filesystem", Skipped: "output directory is missing"}
	}
	if system.Kind == "arc-agent-workspace" {
		options := arcagent.ValidationOptions{}
		if noMermaid {
			options.MermaidValidation = arcagent.MermaidValidationOptional
		}
		report, err := arcagent.ValidateWorkspaceWithOptions(path, options)
		if err != nil {
			return benchmarkValidation{Status: "error", Tool: "arc-agent", Errors: []string{err.Error()}}
		}
		if report.Valid() {
			return benchmarkValidation{Status: "valid", Valid: true, Tool: "arc-agent"}
		}
		return benchmarkValidation{Status: "invalid", Tool: "arc-agent", Errors: validationErrors(report)}
	}
	if noMermaid {
		return benchmarkValidation{Status: "skipped", Tool: "mmdc", Skipped: "--no-mermaid set"}
	}
	return validateBenchmarkMermaid(filepath.Join(path, arcagent.MermaidFilename))
}

func validateBenchmarkMermaid(path string) benchmarkValidation {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return benchmarkValidation{Status: "missing", Tool: "mmdc", Skipped: "diagram.mmd is missing"}
	}
	mmdc, err := exec.LookPath("mmdc")
	if err != nil {
		return benchmarkValidation{Status: "skipped", Tool: "mmdc", Skipped: "mmdc not found"}
	}
	out := filepath.Join(os.TempDir(), fmt.Sprintf("arc-agent-benchmark-%d.svg", time.Now().UnixNano()))
	defer func() { _ = os.Remove(out) }()
	cmd := exec.Command(mmdc, "-q", "-i", path, "-o", out)
	if output, err := cmd.CombinedOutput(); err != nil {
		return benchmarkValidation{Status: "invalid", Tool: "mmdc", Errors: []string{strings.TrimSpace(string(output))}}
	}
	return benchmarkValidation{Status: "valid", Valid: true, Tool: "mmdc"}
}

func validationErrors(report arcagent.ValidationReport) []string {
	var errors []string
	for _, result := range report.Results {
		if result.Status != arcagent.ValidationFail {
			continue
		}
		errors = append(errors, fmt.Sprintf("%s: %s: %s", result.Artifact, result.Rule, result.Message))
	}
	return errors
}

func scoreBenchmarkRun(metrics benchmarkMetrics, validation benchmarkValidation) benchmarkScore {
	dimensions := make(map[string]float64, len(metrics.DimensionScores)+1)
	for name, score := range metrics.DimensionScores {
		dimensions[name] = score
	}
	dimensions["validation"] = validationScore(validation)

	total := 0.0
	for _, score := range dimensions {
		total += score
	}
	return benchmarkScore{
		Total:      roundOne(total),
		Max:        40,
		Dimensions: dimensions,
	}
}

func validationScore(validation benchmarkValidation) float64 {
	switch validation.Status {
	case "valid":
		return 5
	case "skipped":
		return 2.5
	default:
		return 0
	}
}

func coverageHits(text string) map[string]int {
	lower := strings.ToLower(text)
	hits := make(map[string]int, len(coverageTerms))
	for dimension, terms := range coverageTerms {
		hits[dimension] = 0
		for _, term := range terms {
			if strings.Contains(lower, term) {
				hits[dimension]++
			}
		}
	}
	return hits
}

func dimensionScores(hits map[string]int, mermaid string, artifactCompleteness float64) map[string]float64 {
	scores := map[string]float64{
		"artifacts": roundOne(artifactCompleteness * 5),
		"diagram":   diagramScore(mermaid),
	}
	for dimension, terms := range coverageTerms {
		scores[dimension] = roundOne(float64(hits[dimension]) / float64(len(terms)) * 5)
	}
	return scores
}

func diagramScore(mermaid string) float64 {
	lines := nonEmptyLineCount(mermaid)
	edges := len(mermaidEdgePattern.FindAllString(mermaid, -1))
	switch {
	case lines >= 5 && edges >= 4:
		return 5
	case lines >= 3 && edges >= 2:
		return 4
	case lines >= 2 && edges >= 1:
		return 2.5
	default:
		return 0
	}
}

func readBenchmarkText(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

func wordCount(text string) int {
	return len(strings.Fields(text))
}

func nonEmptyLineCount(text string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

func writeBenchmarkScorecard(path string, scorecard benchmarkScorecard) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating scorecard directory: %w", err)
	}
	data, err := json.MarshalIndent(scorecard, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding scorecard: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing scorecard %s: %w", path, err)
	}
	return nil
}

func roundOne(value float64) float64 {
	return math.Round(value*10) / 10
}

func resetBenchmarkOptions() {
	benchmarkOptions.root = "."
	benchmarkOptions.out = filepath.Join("benchmark", "scorecard.json")
	benchmarkOptions.noMermaid = false
}
