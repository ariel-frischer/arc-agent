package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/ariel-frischer/arc-agent/internal/agent"
	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
)

const (
	DirectRunnerName        = "direct"
	DefaultDirectModel      = "opencode-go/kimi-k2.6"
	DefaultDirectMaxRetries = 4
	defaultDirectEndpoint   = "https://opencode.ai/zen/go/v1/chat/completions"
	defaultDirectMaxTokens  = 12000
	defaultDirectTimeout    = 10 * time.Minute
)

var ErrDirectAPIKeyMissing = errors.New("direct runner API key missing")

var directJSONSchemaModels = map[string]struct{}{
	"kimi-k2.5": {},
	"kimi-k2.6": {},
}

type DirectRunnerOptions struct {
	APIKey               string
	Endpoint             string
	Timeout              time.Duration
	Thinking             string
	ThinkingBudgetTokens int
	HTTPClient           *http.Client
}

type DirectRunner struct {
	apiKey               string
	endpoint             string
	client               *http.Client
	thinking             string
	thinkingBudgetTokens int
}

type directChatRequest struct {
	Model          string               `json:"model"`
	Messages       []directMessage      `json:"messages"`
	MaxTokens      int                  `json:"max_tokens"`
	Thinking       *directThinking      `json:"thinking,omitempty"`
	ResponseFormat directResponseFormat `json:"response_format"`
}

type directThinking struct {
	Type         string `json:"type"`
	BudgetTokens int    `json:"budget_tokens,omitempty"`
}

type directMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type directResponseFormat struct {
	Type       string           `json:"type"`
	JSONSchema directJSONSchema `json:"json_schema"`
}

type directJSONSchema struct {
	Name   string         `json:"name"`
	Strict bool           `json:"strict"`
	Schema map[string]any `json:"schema"`
}

type directChatResponse struct {
	Choices []struct {
		Message      directMessage `json:"message"`
		FinishReason string        `json:"finish_reason,omitempty"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type,omitempty"`
		Code    string `json:"code,omitempty"`
	} `json:"error,omitempty"`
}

func NewDirectRunner(opts DirectRunnerOptions) DirectRunner {
	endpoint := strings.TrimSpace(opts.Endpoint)
	if endpoint == "" {
		endpoint = defaultDirectEndpoint
	}
	client := opts.HTTPClient
	if client == nil {
		timeout := opts.Timeout
		if timeout <= 0 {
			timeout = defaultDirectTimeout
		}
		client = &http.Client{Timeout: timeout}
	}
	return DirectRunner{
		apiKey:               strings.TrimSpace(opts.APIKey),
		endpoint:             endpoint,
		client:               client,
		thinking:             normalizeDirectThinking(opts.Thinking),
		thinkingBudgetTokens: normalizeDirectThinkingBudget(opts.Thinking, opts.ThinkingBudgetTokens),
	}
}

func normalizeDirectThinking(value string) string {
	switch strings.TrimSpace(value) {
	case config.DirectThinkingEnabled:
		return config.DirectThinkingEnabled
	case config.DirectThinkingOmit:
		return config.DirectThinkingOmit
	default:
		return config.DirectThinkingDisabled
	}
}

func normalizeDirectThinkingBudget(thinking string, budgetTokens int) int {
	if normalizeDirectThinking(thinking) != config.DirectThinkingEnabled {
		return budgetTokens
	}
	if budgetTokens <= 0 {
		return config.DefaultDirectThinkingBudgetTokens
	}
	return budgetTokens
}

func DirectRunnerAPIKey(explicit string, workDir string) (string, error) {
	if key := strings.TrimSpace(explicit); key != "" {
		return key, nil
	}
	for _, name := range []string{"OPENCODE_GO_API_KEY", "OPENCODE_ZEN_API_KEY", "OPENCODE_API_KEY"} {
		if key := strings.TrimSpace(os.Getenv(name)); key != "" {
			return key, nil
		}
	}
	for _, dir := range uniqueStrings([]string{workDir, "."}) {
		key, err := directAPIKeyFromDotEnv(filepath.Join(dir, ".env"))
		if err != nil {
			return "", err
		}
		if key != "" {
			return key, nil
		}
	}
	secrets, err := config.LoadSecrets(config.DefaultSecretsPath())
	if err != nil {
		return "", err
	}
	if key := strings.TrimSpace(secrets.OpenCodeGoAPIKey); key != "" {
		return key, nil
	}
	return "", fmt.Errorf("%w: set OPENCODE_GO_API_KEY, OPENCODE_ZEN_API_KEY, OPENCODE_API_KEY, or save opencode_go_api_key in %s", ErrDirectAPIKeyMissing, config.DefaultSecretsPath())
}

func directAPIKeyFromDotEnv(path string) (string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(name) {
		case "OPENCODE_GO_API_KEY", "OPENCODE_ZEN_API_KEY", "OPENCODE_API_KEY":
			return strings.Trim(strings.TrimSpace(value), `"'`), nil
		}
	}
	return "", nil
}

func (r DirectRunner) Run(ctx context.Context, prompt string, opts agent.RunOptions) error {
	artifact, err := artifactFromPrompt(prompt)
	if err != nil {
		return err
	}
	model := directModel(opts.Model)
	if !DirectModelSupportsJSONSchema(model) {
		return UnsupportedDirectModelError(model)
	}
	apiKey, err := DirectRunnerAPIKey(r.apiKey, opts.WorkDir)
	if err != nil {
		return err
	}
	thinking := directThinkingControl(r.thinking, r.thinkingBudgetTokens)
	body, err := json.Marshal(directChatRequest{
		Model:     model,
		MaxTokens: defaultDirectMaxTokens,
		Thinking:  thinking,
		Messages: []directMessage{
			{Role: "system", Content: "You generate strict JSON for arc-agent system design artifacts. Return JSON only. Do not use Markdown or code fences."},
			{Role: "user", Content: prompt},
		},
		ResponseFormat: directResponseFormat{
			Type:       "json_schema",
			JSONSchema: directJSONSchema{Name: directSchemaName(artifact), Strict: true, Schema: directSchemaForArtifact(artifact)},
		},
	})
	if err != nil {
		return fmt.Errorf("encoding direct request: %w", err)
	}
	appendDirectRequestLog(opts.LogPath, directRequestLogEntry{
		Endpoint:             r.endpoint,
		Model:                model,
		MaxTokens:            defaultDirectMaxTokens,
		Thinking:             directThinkingLogValue(thinking),
		ThinkingBudgetTokens: r.thinkingBudgetTokens,
		HTTPTimeout:          r.client.Timeout,
		RequestSize:          len(body),
		PromptSize:           len(prompt),
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("creating direct request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	response, err := r.client.Do(req)
	if err != nil {
		return directTransportError(err)
	}
	defer func() {
		_ = response.Body.Close()
	}()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("reading direct response: %w", err)
	}
	appendDirectLog(opts.LogPath, response.Status, responseBody)
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500 {
			return RetryableRunError{Err: fmt.Errorf("direct runner returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))}
		}
		return fmt.Errorf("direct runner returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	content, err := directResponseContent(responseBody)
	if err != nil {
		return err
	}
	if err := writeDirectArtifact(opts.WorkDir, artifact, []byte(content)); err != nil {
		if isRetryableDirectDecodeError(err) {
			return RetryableRunError{Err: err}
		}
		return err
	}
	return nil
}

func directThinkingControl(kind string, budgetTokens int) *directThinking {
	switch normalizeDirectThinking(kind) {
	case config.DirectThinkingOmit:
		return nil
	case config.DirectThinkingEnabled:
		control := &directThinking{Type: config.DirectThinkingEnabled}
		if budgetTokens > 0 {
			control.BudgetTokens = budgetTokens
		}
		return control
	default:
		return &directThinking{Type: config.DirectThinkingDisabled}
	}
}

func directThinkingLogValue(thinking *directThinking) string {
	if thinking == nil {
		return config.DirectThinkingOmit
	}
	return thinking.Type
}

func directTransportError(err error) error {
	wrapped := fmt.Errorf("calling direct runner: %w", err)
	if errors.Is(err, context.Canceled) {
		return wrapped
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return RetryableRunError{Err: wrapped}
	}
	return RetryableRunError{Err: wrapped}
}

type directRequestLogEntry struct {
	Endpoint             string
	Model                string
	MaxTokens            int
	Thinking             string
	ThinkingBudgetTokens int
	HTTPTimeout          time.Duration
	RequestSize          int
	PromptSize           int
}

func appendDirectRequestLog(path string, entry directRequestLogEntry) {
	if path == "" {
		return
	}
	endpoint := entry.Endpoint
	if parsed, err := url.Parse(entry.Endpoint); err == nil && parsed.Host != "" {
		endpoint = parsed.Scheme + "://" + parsed.Host + parsed.EscapedPath()
	}
	var b strings.Builder
	b.WriteString("\n\ndirect request:\n")
	fmt.Fprintf(&b, "endpoint: %s\nmodel: %s\nmax_tokens: %d\nthinking: %s\nhttp_timeout: %s\nrequest_bytes: %d\nprompt_bytes: %d\n", endpoint, entry.Model, entry.MaxTokens, entry.Thinking, entry.HTTPTimeout, entry.RequestSize, entry.PromptSize)
	if entry.ThinkingBudgetTokens > 0 {
		fmt.Fprintf(&b, "thinking_budget_tokens: %d\n", entry.ThinkingBudgetTokens)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer func() {
		_ = f.Close()
	}()
	_, _ = f.WriteString(b.String())
}

func directModel(model string) string {
	value := strings.TrimSpace(model)
	if value == "" || value == agent.DefaultModel {
		value = DefaultDirectModel
	}
	return strings.TrimPrefix(value, "opencode-go/")
}

func DirectModelSupportsJSONSchema(model string) bool {
	_, ok := directJSONSchemaModels[directModel(model)]
	return ok
}

func UnsupportedDirectModelError(model string) error {
	return fmt.Errorf("direct runner model %q does not support OpenCode Go response_format json_schema in arc-agent; use --model %s, --runner auto for agent fallback, or --runner agent/--agentic for provider CLI mode", directModel(model), DefaultDirectModel)
}

var artifactPromptPattern = regexp.MustCompile("Write ONLY `([^`]+)`")

func artifactFromPrompt(prompt string) (string, error) {
	match := artifactPromptPattern.FindStringSubmatch(prompt)
	if len(match) != 2 {
		return "", fmt.Errorf("direct runner could not identify target artifact from prompt")
	}
	switch match[1] {
	case arcagent.RequirementsFilename,
		arcagent.EntitiesFilename,
		arcagent.APIFilename,
		arcagent.HighLevelDesignFilename,
		arcagent.DeepDivesFilename,
		arcagent.DiagramFilename:
		return match[1], nil
	default:
		return "", fmt.Errorf("direct runner does not support artifact %q", match[1])
	}
}

func directResponseContent(data []byte) (string, error) {
	var response directChatResponse
	if err := json.Unmarshal(data, &response); err != nil {
		wrapped := fmt.Errorf("decoding direct response: %w", err)
		if isRetryableDirectDecodeError(err) {
			return "", RetryableRunError{Err: wrapped}
		}
		return "", wrapped
	}
	if response.Error != nil {
		return "", fmt.Errorf("direct runner API error: %s", response.Error.Message)
	}
	if len(response.Choices) == 0 {
		return "", RetryableRunError{Err: fmt.Errorf("direct runner response contained no choices")}
	}
	content := strings.TrimSpace(response.Choices[0].Message.Content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)
	if content == "" {
		finishReason := strings.TrimSpace(response.Choices[0].FinishReason)
		if finishReason != "" {
			return "", RetryableRunError{Err: fmt.Errorf("direct runner response content was empty (finish_reason %s)", finishReason)}
		}
		return "", RetryableRunError{Err: fmt.Errorf("direct runner response content was empty")}
	}
	return content, nil
}

func isRetryableDirectDecodeError(err error) bool {
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return true
	}
	return strings.Contains(err.Error(), "unexpected EOF")
}

func writeDirectArtifact(workDir string, artifact string, data []byte) error {
	var target any
	switch artifact {
	case arcagent.RequirementsFilename:
		target = &arcagent.RequirementsArtifact{}
	case arcagent.EntitiesFilename:
		target = &arcagent.EntitiesArtifact{}
	case arcagent.APIFilename:
		target = &arcagent.APIArtifact{}
	case arcagent.HighLevelDesignFilename:
		target = &arcagent.HighLevelDesignArtifact{}
	case arcagent.DeepDivesFilename:
		target = &arcagent.DeepDivesArtifact{}
	case arcagent.DiagramFilename:
		target = &arcagent.DiagramArtifact{}
	default:
		return fmt.Errorf("unsupported direct artifact %q", artifact)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decoding direct JSON for %s: %w", artifact, err)
	}
	canonicalizeDirectSchemaVersion(target)
	out, err := yaml.Marshal(target)
	if err != nil {
		return fmt.Errorf("encoding %s YAML: %w", artifact, err)
	}
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return fmt.Errorf("creating workspace %s: %w", workDir, err)
	}
	path := filepath.Join(workDir, artifact)
	if err := os.WriteFile(path, out, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

func canonicalizeDirectSchemaVersion(target any) {
	switch artifact := target.(type) {
	case *arcagent.RequirementsArtifact:
		artifact.SchemaVersion = "1.0"
	case *arcagent.EntitiesArtifact:
		artifact.SchemaVersion = "1.0"
	case *arcagent.APIArtifact:
		artifact.SchemaVersion = "1.0"
	case *arcagent.HighLevelDesignArtifact:
		artifact.SchemaVersion = "1.0"
	case *arcagent.DeepDivesArtifact:
		artifact.SchemaVersion = "1.0"
	case *arcagent.DiagramArtifact:
		artifact.SchemaVersion = "1.0"
	}
}

func appendDirectLog(path string, status string, body []byte) {
	if strings.TrimSpace(path) == "" {
		return
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer func() {
		_ = file.Close()
	}()
	_, _ = fmt.Fprintf(file, "direct response: %s\n%s\n", status, body)
}

func directSchemaName(artifact string) string {
	return strings.TrimSuffix(strings.TrimPrefix(artifact, artifact[:3]), filepath.Ext(artifact))
}

func directSchemaForArtifact(artifact string) map[string]any {
	switch artifact {
	case arcagent.RequirementsFilename:
		return objectSchema([]string{"schema_version", "problem", "functional_requirements", "non_functional_requirements", "cap_choice", "latency_targets", "throughput", "scalability", "durability", "out_of_scope", "assumptions"}, map[string]any{
			"schema_version":              schemaVersionSchema(),
			"problem":                     stringSchema(),
			"functional_requirements":     arraySchema(objectSchema([]string{"id", "description"}, map[string]any{"id": stringSchema(), "description": stringSchema()})),
			"non_functional_requirements": arraySchema(objectSchema([]string{"id", "category", "description", "measurable_target"}, map[string]any{"id": stringSchema(), "category": stringSchema(), "description": stringSchema(), "measurable_target": stringSchema()})),
			"cap_choice":                  objectSchema([]string{"choice", "rationale"}, map[string]any{"choice": stringSchema(), "rationale": stringSchema()}),
			"latency_targets":             arraySchema(objectSchema([]string{"operation", "target"}, map[string]any{"operation": stringSchema(), "target": stringSchema()})),
			"throughput":                  stringSchema(),
			"scalability":                 stringSchema(),
			"durability":                  stringSchema(),
			"out_of_scope":                stringArraySchema(),
			"assumptions":                 stringArraySchema(),
		})
	case arcagent.EntitiesFilename:
		field := objectSchema([]string{"name", "type", "description"}, map[string]any{"name": stringSchema(), "type": stringSchema(), "description": stringSchema()})
		return objectSchema([]string{"schema_version", "entities"}, map[string]any{"schema_version": schemaVersionSchema(), "entities": arraySchema(objectSchema([]string{"name", "description", "id_field", "fields"}, map[string]any{"name": stringSchema(), "description": stringSchema(), "id_field": stringSchema(), "fields": arraySchema(field)}))})
	case arcagent.APIFilename:
		endpoint := objectSchema([]string{"method", "path", "description", "response", "status_codes"}, map[string]any{"method": stringSchema(), "path": stringSchema(), "description": stringSchema(), "request": stringSchema(), "response": stringSchema(), "status_codes": arraySchema(map[string]any{"type": "integer"}), "pagination": stringSchema(), "async": objectSchema([]string{"accepted_status", "status_path"}, map[string]any{"accepted_status": map[string]any{"type": "integer"}, "status_path": stringSchema()})})
		group := objectSchema([]string{"name", "requirement_ids", "endpoints"}, map[string]any{"name": stringSchema(), "requirement_ids": stringArraySchema(), "endpoints": arraySchema(endpoint)})
		return objectSchema([]string{"schema_version", "interface_style", "endpoint_groups"}, map[string]any{"schema_version": schemaVersionSchema(), "interface_style": stringSchema(), "endpoint_groups": arraySchema(group)})
	case arcagent.HighLevelDesignFilename:
		tier := objectSchema([]string{"summary", "tradeoffs"}, map[string]any{"summary": stringSchema(), "tradeoffs": stringArraySchema()})
		return objectSchema([]string{"schema_version", "components", "data_stores", "request_flows", "solution_progression", "summary", "key_decisions"}, map[string]any{
			"schema_version":       schemaVersionSchema(),
			"components":           arraySchema(objectSchema([]string{"name", "description", "responsibilities", "rationale", "operational_concerns"}, map[string]any{"name": stringSchema(), "description": stringSchema(), "responsibilities": stringArraySchema(), "rationale": stringSchema(), "operational_concerns": stringArraySchema()})),
			"data_stores":          arraySchema(objectSchema([]string{"name", "type", "description"}, map[string]any{"name": stringSchema(), "type": stringSchema(), "description": stringSchema()})),
			"request_flows":        arraySchema(objectSchema([]string{"name", "steps"}, map[string]any{"name": stringSchema(), "steps": stringArraySchema()})),
			"solution_progression": arraySchema(objectSchema([]string{"requirement_id", "bad", "good", "great"}, map[string]any{"requirement_id": stringSchema(), "bad": tier, "good": tier, "great": tier})),
			"summary":              stringSchema(),
			"key_decisions":        arraySchema(objectSchema([]string{"decision", "rationale", "tradeoffs"}, map[string]any{"decision": stringSchema(), "rationale": stringSchema(), "tradeoffs": stringArraySchema()})),
		})
	case arcagent.DeepDivesFilename:
		return objectSchema([]string{"schema_version", "deep_dives", "review"}, map[string]any{"schema_version": schemaVersionSchema(), "deep_dives": arraySchema(objectSchema([]string{"id", "title", "addresses", "summary", "risks", "mitigations"}, map[string]any{"id": stringSchema(), "title": stringSchema(), "addresses": stringArraySchema(), "summary": stringSchema(), "risks": stringArraySchema(), "mitigations": stringArraySchema()})), "review": objectSchema([]string{"risks", "gaps", "assumptions"}, map[string]any{"risks": stringArraySchema(), "gaps": stringArraySchema(), "assumptions": stringArraySchema()})})
	case arcagent.DiagramFilename:
		return objectSchema([]string{"schema_version", "title", "intent", "description", "mermaid", "referenced_components"}, map[string]any{"schema_version": schemaVersionSchema(), "title": stringSchema(), "intent": objectSchema([]string{"purpose", "constraints"}, map[string]any{"purpose": stringSchema(), "constraints": stringArraySchema()}), "description": stringSchema(), "mermaid": stringSchema(), "referenced_components": stringArraySchema(), "notes": stringArraySchema()})
	default:
		return objectSchema(nil, nil)
	}
}

func objectSchema(required []string, properties map[string]any) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             required,
		"properties":           properties,
	}
}

func arraySchema(item map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": item}
}

func stringArraySchema() map[string]any {
	return arraySchema(stringSchema())
}

func stringSchema() map[string]any {
	return map[string]any{"type": "string"}
}

func schemaVersionSchema() map[string]any {
	return map[string]any{"type": "string", "enum": []string{"1.0"}}
}
