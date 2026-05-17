// Command probe_opencode_go_structured checks whether OpenCode Go chat models
// accept JSON-schema response_format and return usable structured artifacts.
//
// Usage:
//
//	OPENCODE_GO_API_KEY=... go run ./scripts/probe_opencode_go_structured.go
//	go run ./scripts/probe_opencode_go_structured.go -models deepseek-v4-pro,kimi-k2.6 -out /tmp/probe.jsonl
//	go run ./scripts/probe_opencode_go_structured.go -models kimi-k2.6 -kimi-controls -out /tmp/kimi-controls.jsonl
//	go run ./scripts/probe_opencode_go_structured.go -print-request
//
// The script loads .env by default. It also checks OPENCODE_ZEN_API_KEY and
// OPENCODE_API_KEY.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultChatEndpoint     = "https://opencode.ai/zen/go/v1/chat/completions"
	defaultMessagesEndpoint = "https://opencode.ai/zen/go/v1/messages"
)

type message struct {
	Role             string `json:"role"`
	Content          string `json:"content"`
	ReasoningContent string `json:"reasoning_content,omitempty"`
}

type chatRequest struct {
	Model          string      `json:"model"`
	Messages       []message   `json:"messages"`
	Temperature    float64     `json:"temperature"`
	MaxTokens      int         `json:"max_tokens"`
	ResponseFormat interface{} `json:"response_format,omitempty"`
}

type chatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Message      message `json:"message"`
		FinishReason string  `json:"finish_reason,omitempty"`
	} `json:"choices"`
	Usage json.RawMessage `json:"usage,omitempty"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type,omitempty"`
		Code    string `json:"code,omitempty"`
	} `json:"error,omitempty"`
}

type messagesRequest struct {
	Model      string        `json:"model"`
	System     string        `json:"system,omitempty"`
	Messages   []message     `json:"messages"`
	MaxTokens  int           `json:"max_tokens"`
	Tools      []messageTool `json:"tools,omitempty"`
	ToolChoice interface{}   `json:"tool_choice,omitempty"`
}

type messageTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

type messagesResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Content []struct {
		Type  string          `json:"type"`
		Text  string          `json:"text,omitempty"`
		Name  string          `json:"name,omitempty"`
		Input json.RawMessage `json:"input,omitempty"`
	} `json:"content"`
	Usage json.RawMessage `json:"usage,omitempty"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type,omitempty"`
	} `json:"error,omitempty"`
}

type requirementsProbe struct {
	SchemaVersion             string                     `json:"schema_version"`
	Problem                   string                     `json:"problem"`
	FunctionalRequirements    []requirement              `json:"functional_requirements"`
	NonFunctionalRequirements []nonFunctionalRequirement `json:"non_functional_requirements"`
	CAPChoice                 capChoice                  `json:"cap_choice"`
	LatencyTargets            []latencyTarget            `json:"latency_targets"`
	Throughput                string                     `json:"throughput"`
	Scalability               string                     `json:"scalability"`
	Durability                string                     `json:"durability"`
	OutOfScope                []string                   `json:"out_of_scope"`
	Assumptions               []string                   `json:"assumptions"`
	Extra                     map[string]json.RawMessage `json:"-"`
}

type requirement struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

type nonFunctionalRequirement struct {
	ID               string `json:"id"`
	Category         string `json:"category"`
	Description      string `json:"description"`
	MeasurableTarget string `json:"measurable_target"`
}

type capChoice struct {
	Choice    string `json:"choice"`
	Rationale string `json:"rationale"`
}

type latencyTarget struct {
	Operation string `json:"operation"`
	Target    string `json:"target"`
}

type probeResult struct {
	Variant        string          `json:"variant,omitempty"`
	Model          string          `json:"model"`
	Endpoint       string          `json:"endpoint"`
	StartedAt      time.Time       `json:"started_at"`
	DurationMS     int64           `json:"duration_ms"`
	HTTPStatus     int             `json:"http_status"`
	RequestError   string          `json:"request_error,omitempty"`
	APIError       string          `json:"api_error,omitempty"`
	FinishReason   string          `json:"finish_reason,omitempty"`
	HasReasoning   bool            `json:"has_reasoning,omitempty"`
	AcceptedSchema bool            `json:"accepted_schema"`
	ParseOK        bool            `json:"parse_ok"`
	ShapeOK        bool            `json:"shape_ok"`
	ShapeErrors    []string        `json:"shape_errors,omitempty"`
	ContentPreview string          `json:"content_preview,omitempty"`
	Usage          json.RawMessage `json:"usage,omitempty"`
}

type chatControlVariant struct {
	Name string
	Body interface{}
}

func main() {
	endpoint := flag.String("endpoint", "", "override endpoint; defaults by model")
	models := flag.String("models", "deepseek-v4-pro,deepseek-v4-flash,kimi-k2.6", "comma-separated model IDs")
	outPath := flag.String("out", "", "optional JSONL output path")
	timeout := flag.Duration("timeout", 90*time.Second, "per-model request timeout")
	noSchema := flag.Bool("no-schema", false, "omit response_format json_schema and rely on prompt-only JSON")
	printRequest := flag.Bool("print-request", false, "print one sample request body and exit without calling the API")
	kimiControls := flag.Bool("kimi-controls", false, "run Kimi chat/completions request-control variants")
	variants := flag.String("variants", "", "comma-separated Kimi control variants to run with -kimi-controls")
	flag.Parse()

	if err := loadDotEnv(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		fatalf("load .env: %v", err)
	}

	if *printRequest {
		if err := printSampleRequest(*endpoint, firstModel(*models), !*noSchema); err != nil {
			fatalf("print request: %v", err)
		}
		return
	}

	apiKey := firstEnv("OPENCODE_GO_API_KEY", "OPENCODE_ZEN_API_KEY", "OPENCODE_API_KEY")
	if apiKey == "" {
		fatalf("set OPENCODE_GO_API_KEY, OPENCODE_ZEN_API_KEY, or OPENCODE_API_KEY")
	}

	out := io.Discard
	var file *os.File
	if strings.TrimSpace(*outPath) != "" {
		var err error
		file, err = os.OpenFile(*outPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			fatalf("open output: %v", err)
		}
		defer func() {
			_ = file.Close()
		}()
		out = file
	}

	client := &http.Client{}
	for _, model := range splitCSV(*models) {
		if *kimiControls {
			for _, variant := range filterChatControlVariants(newKimiControlVariants(model, !*noSchema), *variants) {
				result := runChatProbe(client, apiKey, endpointForModel(*endpoint, model), model, variant, *timeout, !*noSchema)
				printSummary(result)
				if err := writeJSONL(out, result); err != nil {
					fatalf("write output: %v", err)
				}
			}
			continue
		}
		result := runProbe(client, apiKey, *endpoint, model, *timeout, !*noSchema)
		printSummary(result)
		if err := writeJSONL(out, result); err != nil {
			fatalf("write output: %v", err)
		}
	}
}

func runChatProbe(
	client *http.Client,
	apiKey string,
	endpoint string,
	model string,
	variant chatControlVariant,
	timeout time.Duration,
	useSchema bool,
) probeResult {
	started := time.Now()
	result := probeResult{
		Variant:   variant.Name,
		Model:     model,
		Endpoint:  endpoint,
		StartedAt: started.UTC(),
	}

	content, status, usage, finishReason, hasReasoning, apiErr, reqErr := postChat(client, apiKey, endpoint, variant.Body, timeout)
	result.DurationMS = time.Since(started).Milliseconds()
	result.HTTPStatus = status
	result.Usage = usage
	result.FinishReason = finishReason
	result.HasReasoning = hasReasoning
	result.RequestError = errorString(reqErr)
	result.APIError = apiErr
	result.AcceptedSchema = useSchema && status >= 200 && status < 300 && apiErr == "" && reqErr == nil
	result.ContentPreview = truncate(singleLine(content), 500)

	if reqErr != nil || apiErr != "" {
		return result
	}
	artifact, parseErr := parseProbe(content)
	if parseErr != nil {
		result.ShapeErrors = []string{parseErr.Error()}
		return result
	}
	result.ParseOK = true
	result.ShapeErrors = validateProbe(artifact)
	result.ShapeOK = len(result.ShapeErrors) == 0
	return result
}

func runProbe(client *http.Client, apiKey, endpoint, model string, timeout time.Duration, useSchema bool) probeResult {
	started := time.Now()
	resolvedEndpoint := endpointForModel(endpoint, model)
	result := probeResult{
		Model:     model,
		Endpoint:  resolvedEndpoint,
		StartedAt: started.UTC(),
	}

	var content string
	var status int
	var usage json.RawMessage
	var apiErr string
	var reqErr error
	if isMessagesModel(model, resolvedEndpoint) {
		content, status, usage, apiErr, reqErr = postMessages(client, apiKey, resolvedEndpoint, newMessagesRequest(model, useSchema), timeout)
	} else {
		var finishReason string
		var hasReasoning bool
		content, status, usage, finishReason, hasReasoning, apiErr, reqErr = postChat(client, apiKey, resolvedEndpoint, newChatRequest(model, useSchema), timeout)
		result.FinishReason = finishReason
		result.HasReasoning = hasReasoning
	}

	result.DurationMS = time.Since(started).Milliseconds()
	result.HTTPStatus = status
	result.Usage = usage
	result.RequestError = errorString(reqErr)
	result.APIError = apiErr
	result.AcceptedSchema = useSchema && status >= 200 && status < 300 && apiErr == "" && reqErr == nil
	result.ContentPreview = truncate(singleLine(content), 500)

	if reqErr != nil || apiErr != "" {
		return result
	}

	artifact, parseErr := parseProbe(content)
	if parseErr != nil {
		result.ShapeErrors = []string{parseErr.Error()}
		return result
	}
	result.ParseOK = true
	result.ShapeErrors = validateProbe(artifact)
	result.ShapeOK = len(result.ShapeErrors) == 0
	return result
}

func newChatRequest(model string, useSchema bool) chatRequest {
	body := chatRequest{
		Model:       model,
		Temperature: 0,
		MaxTokens:   2200,
		Messages: []message{
			{
				Role:    "system",
				Content: "You generate strict JSON for CLI workflow artifacts. Return JSON only. No Markdown. No code fences.",
			},
			{
				Role:    "user",
				Content: probePrompt(),
			},
		},
	}
	if useSchema {
		body.ResponseFormat = responseFormat()
	}
	return body
}

func newKimiControlVariants(model string, useSchema bool) []chatControlVariant {
	base := map[string]interface{}{
		"model": model,
		"messages": []message{
			{
				Role:    "system",
				Content: "You generate strict JSON for CLI workflow artifacts. Return JSON only. No Markdown. No code fences.",
			},
			{
				Role:    "user",
				Content: probePrompt(),
			},
		},
	}
	if useSchema {
		base["response_format"] = responseFormat()
	}

	return []chatControlVariant{
		{Name: "current", Body: withChatControls(base, map[string]interface{}{"temperature": 0, "max_tokens": 2200})},
		{Name: "omit_temperature", Body: withChatControls(base, map[string]interface{}{"max_tokens": 2200})},
		{Name: "thinking_disabled", Body: withChatControls(base, map[string]interface{}{"temperature": 0, "max_tokens": 2200, "thinking": map[string]interface{}{"type": "disabled"}})},
		{Name: "thinking_enabled", Body: withChatControls(base, map[string]interface{}{"temperature": 0, "max_tokens": 2200, "thinking": map[string]interface{}{"type": "enabled"}})},
		{Name: "max_completion_tokens_only", Body: withChatControls(base, map[string]interface{}{"temperature": 0, "max_completion_tokens": 2200})},
		{Name: "max_tokens_and_max_completion_tokens", Body: withChatControls(base, map[string]interface{}{"temperature": 0, "max_tokens": 2200, "max_completion_tokens": 2200})},
		{Name: "thinking_budget_tokens", Body: withChatControls(base, map[string]interface{}{"temperature": 0, "max_tokens": 2200, "thinking": map[string]interface{}{"type": "enabled", "budget_tokens": 256}})},
		{Name: "thinking_budget_tokens_1024", Body: withChatControls(base, map[string]interface{}{"temperature": 0, "max_tokens": 2200, "thinking": map[string]interface{}{"type": "enabled", "budget_tokens": 1024}})},
	}
}

func withChatControls(base map[string]interface{}, controls map[string]interface{}) map[string]interface{} {
	body := make(map[string]interface{}, len(base)+len(controls))
	for key, value := range base {
		body[key] = value
	}
	for key, value := range controls {
		body[key] = value
	}
	return body
}

func filterChatControlVariants(variants []chatControlVariant, names string) []chatControlVariant {
	wanted := map[string]struct{}{}
	for _, name := range splitCSV(names) {
		wanted[name] = struct{}{}
	}
	if len(wanted) == 0 {
		return variants
	}

	filtered := make([]chatControlVariant, 0, len(wanted))
	for _, variant := range variants {
		if _, ok := wanted[variant.Name]; ok {
			filtered = append(filtered, variant)
		}
	}
	return filtered
}

func newMessagesRequest(model string, useSchema bool) messagesRequest {
	body := messagesRequest{
		Model:     model,
		System:    "You generate strict JSON for CLI workflow artifacts. Return JSON only. No Markdown. No code fences.",
		MaxTokens: 2200,
		Messages: []message{
			{
				Role:    "user",
				Content: probePrompt(),
			},
		},
	}
	if useSchema {
		body.Tools = []messageTool{
			{
				Name:        "emit_requirements",
				Description: "Emit the requirements artifact as structured JSON.",
				InputSchema: schema(),
			},
		}
		body.ToolChoice = map[string]string{
			"type": "tool",
			"name": "emit_requirements",
		}
	}
	return body
}

func postChat(
	client *http.Client,
	apiKey string,
	endpoint string,
	body interface{},
	timeout time.Duration,
) (string, int, json.RawMessage, string, bool, string, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return "", 0, nil, "", false, "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return "", 0, nil, "", false, "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", 0, nil, "", false, "", err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", resp.StatusCode, nil, "", false, "", err
	}

	var parsed chatResponse
	if err := json.Unmarshal(responseData, &parsed); err != nil {
		return string(responseData), resp.StatusCode, nil, "", false, "response was not OpenAI-compatible JSON", nil
	}
	if parsed.Error != nil {
		return string(responseData), resp.StatusCode, parsed.Usage, "", false, parsed.Error.Message, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return string(responseData), resp.StatusCode, parsed.Usage, "", false, fmt.Sprintf("unexpected HTTP status %d", resp.StatusCode), nil
	}
	if len(parsed.Choices) == 0 {
		return "", resp.StatusCode, parsed.Usage, "", false, "response had no choices", nil
	}
	message := parsed.Choices[0].Message
	hasReasoning := strings.TrimSpace(message.ReasoningContent) != ""
	return message.Content, resp.StatusCode, parsed.Usage, parsed.Choices[0].FinishReason, hasReasoning, "", nil
}

func postMessages(
	client *http.Client,
	apiKey string,
	endpoint string,
	body messagesRequest,
	timeout time.Duration,
) (string, int, json.RawMessage, string, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return "", 0, nil, "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return "", 0, nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := client.Do(req)
	if err != nil {
		return "", 0, nil, "", err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	responseData, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", resp.StatusCode, nil, "", err
	}

	var parsed messagesResponse
	if err := json.Unmarshal(responseData, &parsed); err != nil {
		return string(responseData), resp.StatusCode, nil, "response was not Anthropic-compatible JSON", nil
	}
	if parsed.Error != nil {
		return string(responseData), resp.StatusCode, parsed.Usage, parsed.Error.Message, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return string(responseData), resp.StatusCode, parsed.Usage, fmt.Sprintf("unexpected HTTP status %d", resp.StatusCode), nil
	}
	if len(parsed.Content) == 0 {
		return "", resp.StatusCode, parsed.Usage, "response had no content blocks", nil
	}
	for _, block := range parsed.Content {
		if block.Type == "tool_use" && len(block.Input) > 0 {
			return string(block.Input), resp.StatusCode, parsed.Usage, "", nil
		}
	}
	for _, block := range parsed.Content {
		if strings.TrimSpace(block.Text) != "" {
			return block.Text, resp.StatusCode, parsed.Usage, "", nil
		}
	}
	return "", resp.StatusCode, parsed.Usage, "", nil
}

func parseProbe(content string) (requirementsProbe, error) {
	var artifact requirementsProbe
	clean := strings.TrimSpace(content)
	clean = strings.TrimPrefix(clean, "```json")
	clean = strings.TrimPrefix(clean, "```")
	clean = strings.TrimSuffix(clean, "```")
	clean = strings.TrimSpace(clean)
	if clean == "" {
		return artifact, errors.New("empty content")
	}
	if err := json.Unmarshal([]byte(clean), &artifact); err != nil {
		return artifact, fmt.Errorf("parse JSON: %w", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(clean), &raw); err == nil {
		for _, key := range expectedKeys() {
			delete(raw, key)
		}
		if len(raw) > 0 {
			artifact.Extra = raw
		}
	}
	return artifact, nil
}

func validateProbe(artifact requirementsProbe) []string {
	var errs []string
	if artifact.SchemaVersion != "1" {
		errs = append(errs, "schema_version must be 1")
	}
	if strings.TrimSpace(artifact.Problem) == "" {
		errs = append(errs, "problem is required")
	}
	if len(artifact.FunctionalRequirements) < 3 {
		errs = append(errs, "functional_requirements must contain at least 3 items")
	}
	for i, item := range artifact.FunctionalRequirements {
		if !strings.HasPrefix(item.ID, "FR-") {
			errs = append(errs, fmt.Sprintf("functional_requirements[%d].id must start with FR-", i))
		}
		if strings.TrimSpace(item.Description) == "" {
			errs = append(errs, fmt.Sprintf("functional_requirements[%d].description is required", i))
		}
	}
	if len(artifact.NonFunctionalRequirements) < 2 {
		errs = append(errs, "non_functional_requirements must contain at least 2 items")
	}
	for i, item := range artifact.NonFunctionalRequirements {
		if !strings.HasPrefix(item.ID, "NFR-") {
			errs = append(errs, fmt.Sprintf("non_functional_requirements[%d].id must start with NFR-", i))
		}
		if strings.TrimSpace(item.MeasurableTarget) == "" {
			errs = append(errs, fmt.Sprintf("non_functional_requirements[%d].measurable_target is required", i))
		}
	}
	if artifact.CAPChoice.Choice != "CP" && artifact.CAPChoice.Choice != "AP" {
		errs = append(errs, "cap_choice.choice must be CP or AP")
	}
	if len(artifact.LatencyTargets) == 0 {
		errs = append(errs, "latency_targets must contain at least 1 item")
	}
	if strings.TrimSpace(artifact.Throughput) == "" {
		errs = append(errs, "throughput is required")
	}
	if len(artifact.Extra) > 0 {
		keys := make([]string, 0, len(artifact.Extra))
		for key := range artifact.Extra {
			keys = append(keys, key)
		}
		errs = append(errs, "unexpected top-level keys: "+strings.Join(keys, ", "))
	}
	return errs
}

func responseFormat() map[string]interface{} {
	return map[string]interface{}{
		"type": "json_schema",
		"json_schema": map[string]interface{}{
			"name":   "arc_agent_requirements_probe",
			"strict": true,
			"schema": schema(),
		},
	}
}

func schema() map[string]interface{} {
	stringProp := map[string]interface{}{"type": "string"}
	requirementSchema := object(map[string]interface{}{
		"id":          stringProp,
		"description": stringProp,
	}, []string{"id", "description"})

	return object(map[string]interface{}{
		"schema_version": map[string]interface{}{"type": "string", "enum": []string{"1"}},
		"problem":        stringProp,
		"functional_requirements": map[string]interface{}{
			"type":     "array",
			"minItems": 3,
			"items":    requirementSchema,
		},
		"non_functional_requirements": map[string]interface{}{
			"type":     "array",
			"minItems": 2,
			"items": object(map[string]interface{}{
				"id":                stringProp,
				"category":          stringProp,
				"description":       stringProp,
				"measurable_target": stringProp,
			}, []string{"id", "category", "description", "measurable_target"}),
		},
		"cap_choice": object(map[string]interface{}{
			"choice":    map[string]interface{}{"type": "string", "enum": []string{"CP", "AP"}},
			"rationale": stringProp,
		}, []string{"choice", "rationale"}),
		"latency_targets": map[string]interface{}{
			"type":     "array",
			"minItems": 1,
			"items": object(map[string]interface{}{
				"operation": stringProp,
				"target":    stringProp,
			}, []string{"operation", "target"}),
		},
		"throughput":  stringProp,
		"scalability": stringProp,
		"durability":  stringProp,
		"out_of_scope": map[string]interface{}{
			"type":  "array",
			"items": stringProp,
		},
		"assumptions": map[string]interface{}{
			"type":  "array",
			"items": stringProp,
		},
	}, expectedKeys())
}

func object(properties map[string]interface{}, required []string) map[string]interface{} {
	return map[string]interface{}{
		"type":                 "object",
		"properties":           properties,
		"required":             required,
		"additionalProperties": false,
	}
}

func probePrompt() string {
	return `Generate a requirements artifact for this system design prompt:

Design a URL shortener like Bitly.

Rules:
- Return one JSON object only.
- Use schema_version "1".
- Include 3-5 functional requirements with IDs FR-1, FR-2, ...
- Include 2-4 non-functional requirements with IDs NFR-1, NFR-2, ...
- Include cap_choice.choice as CP or AP.
- Keep descriptions concise and measurable where possible.`
}

func expectedKeys() []string {
	return []string{
		"schema_version",
		"problem",
		"functional_requirements",
		"non_functional_requirements",
		"cap_choice",
		"latency_targets",
		"throughput",
		"scalability",
		"durability",
		"out_of_scope",
		"assumptions",
	}
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			items = append(items, item)
		}
	}
	return items
}

func firstModel(models string) string {
	items := splitCSV(models)
	if len(items) == 0 {
		return "deepseek-v4-pro"
	}
	return items[0]
}

func endpointForModel(override string, model string) string {
	if strings.TrimSpace(override) != "" {
		return strings.TrimSpace(override)
	}
	if strings.HasPrefix(model, "minimax-") {
		return defaultMessagesEndpoint
	}
	return defaultChatEndpoint
}

func isMessagesModel(model string, endpoint string) bool {
	return strings.Contains(endpoint, "/messages") || strings.HasPrefix(model, "minimax-")
}

func printSampleRequest(endpoint string, model string, useSchema bool) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if isMessagesModel(model, endpointForModel(endpoint, model)) {
		return encoder.Encode(newMessagesRequest(model, useSchema))
	}
	return encoder.Encode(newChatRequest(model, useSchema))
}

func firstEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

func loadDotEnv(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for lineNumber, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return fmt.Errorf("%s:%d: expected KEY=value", path, lineNumber+1)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return fmt.Errorf("%s:%d: empty key", path, lineNumber+1)
		}
		value = strings.TrimSpace(value)
		if unquoted, err := strconv.Unquote(value); err == nil {
			value = unquoted
		}
		if os.Getenv(key) != "" {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("%s:%d: setting %s: %w", path, lineNumber+1, key, err)
		}
	}
	return nil
}

func printSummary(result probeResult) {
	status := "FAIL"
	if result.ShapeOK {
		status = "OK"
	} else if result.ParseOK {
		status = "SHAPE"
	} else if result.HTTPStatus >= 200 && result.HTTPStatus < 300 && result.RequestError == "" && result.APIError == "" {
		status = "PARSE"
	}

	label := result.Model
	if result.Variant != "" {
		label = result.Model + "/" + result.Variant
	}
	fmt.Printf("%-6s model=%-44s http=%d duration=%dms schema_format=%t parse=%t shape=%t",
		status,
		label,
		result.HTTPStatus,
		result.DurationMS,
		result.AcceptedSchema,
		result.ParseOK,
		result.ShapeOK,
	)
	if result.FinishReason != "" {
		fmt.Printf(" finish_reason=%s", result.FinishReason)
	}
	if result.HasReasoning {
		fmt.Print(" reasoning_content=true")
	}
	fmt.Println()
	if result.RequestError != "" {
		fmt.Printf("  request_error: %s\n", result.RequestError)
	}
	if result.APIError != "" {
		fmt.Printf("  api_error: %s\n", result.APIError)
	}
	for _, err := range result.ShapeErrors {
		fmt.Printf("  - %s\n", err)
	}
	if result.ContentPreview != "" && !result.ShapeOK {
		fmt.Printf("  preview: %s\n", result.ContentPreview)
	}
}

func writeJSONL(w io.Writer, result probeResult) error {
	if w == io.Discard {
		return nil
	}
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func singleLine(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "..."
}

func fatalf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
