package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ariel-frischer/arc-agent/internal/agent"
	"github.com/ariel-frischer/arc-agent/internal/config"
	"github.com/ariel-frischer/arc-agent/pkg/arcagent"
)

func TestDirectRunnerWritesValidatedYAMLFromStructuredJSON(t *testing.T) {
	dir := t.TempDir()
	var request directChatRequest
	var rawRequest map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("request path = %q, want /v1/chat/completions", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("authorization header = %q", got)
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("reading request: %v", err)
		}
		if err := json.Unmarshal(data, &request); err != nil {
			t.Fatalf("decoding request: %v", err)
		}
		if err := json.Unmarshal(data, &rawRequest); err != nil {
			t.Fatalf("decoding raw request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"content": "{\"schema_version\":\"1.0\",\"problem\":\"Design chat\",\"functional_requirements\":[{\"id\":\"FR-001\",\"description\":\"Users can send messages\"}],\"non_functional_requirements\":[{\"id\":\"NFR-001\",\"category\":\"latency\",\"description\":\"Messages should arrive quickly\",\"measurable_target\":\"p95 under 200ms\"}],\"cap_choice\":{\"choice\":\"AP\",\"rationale\":\"Availability matters for chat delivery\"},\"latency_targets\":[{\"operation\":\"send message\",\"target\":\"p95 under 200ms\"}],\"throughput\":\"10000 messages per second\",\"scalability\":\"Scale chat services horizontally by room partition\",\"durability\":\"Persist accepted messages before fanout\",\"out_of_scope\":[\"payments\"],\"assumptions\":[\"authenticated users\"]}"
				}
			}]
		}`))
	}))
	t.Cleanup(server.Close)

	runner := NewDirectRunner(DirectRunnerOptions{
		APIKey:   "test-key",
		Endpoint: server.URL + "/v1/chat/completions",
	})

	err := runner.Run(context.Background(), "Write ONLY `01-requirements.yaml`", agent.RunOptions{
		Model:   "kimi-k2.6",
		WorkDir: dir,
	})
	if err != nil {
		t.Fatalf("running direct stage: %v", err)
	}

	if request.Model != "kimi-k2.6" {
		t.Fatalf("model = %q", request.Model)
	}
	if request.MaxTokens != defaultDirectMaxTokens {
		t.Fatalf("max tokens = %d, want %d", request.MaxTokens, defaultDirectMaxTokens)
	}
	if _, ok := rawRequest["temperature"]; ok {
		t.Fatal("direct Kimi request should omit temperature")
	}
	thinking, ok := rawRequest["thinking"].(map[string]any)
	if !ok {
		t.Fatalf("thinking = %#v, want object", rawRequest["thinking"])
	}
	if thinking["type"] != "disabled" {
		t.Fatalf("thinking.type = %#v, want disabled", thinking["type"])
	}
	if request.ResponseFormat.Type != "json_schema" || request.ResponseFormat.JSONSchema.Name != "requirements" {
		t.Fatalf("unexpected response format: %+v", request.ResponseFormat)
	}
	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.RequirementsFilename), "schema_version: \"1.0\"")
	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.RequirementsFilename), "functional_requirements:")

	report, err := arcagent.ValidateWorkspaceArtifactReferences(dir, arcagent.RequirementsFilename)
	if err != nil {
		t.Fatalf("validating requirements: %v", err)
	}
	if !report.Valid() {
		t.Fatalf("requirements should validate: %s", report.Error())
	}
}

func TestDirectRunnerDefaultTimeoutAllowsLargeStagesMoreTime(t *testing.T) {
	runner := NewDirectRunner(DirectRunnerOptions{})
	if runner.client.Timeout != defaultDirectTimeout {
		t.Fatalf("timeout = %s, want %s", runner.client.Timeout, defaultDirectTimeout)
	}
}

func TestDirectRunnerUsesConfiguredTimeout(t *testing.T) {
	runner := NewDirectRunner(DirectRunnerOptions{Timeout: 17 * time.Minute})
	if runner.client.Timeout != 17*time.Minute {
		t.Fatalf("timeout = %s, want 17m0s", runner.client.Timeout)
	}
}

func TestDirectRunnerCanOmitThinkingControl(t *testing.T) {
	dir := t.TempDir()
	var rawRequest map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&rawRequest); err != nil {
			t.Fatalf("decoding request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"content": "{\"schema_version\":\"1.0\",\"problem\":\"Design chat\",\"functional_requirements\":[{\"id\":\"FR-001\",\"description\":\"Users can send messages\"}],\"non_functional_requirements\":[{\"id\":\"NFR-001\",\"category\":\"latency\",\"description\":\"Messages should arrive quickly\",\"measurable_target\":\"p95 under 200ms\"}],\"cap_choice\":{\"choice\":\"AP\",\"rationale\":\"Availability matters for chat delivery\"},\"latency_targets\":[{\"operation\":\"send message\",\"target\":\"p95 under 200ms\"}],\"throughput\":\"10000 messages per second\",\"scalability\":\"Scale chat services horizontally by room partition\",\"durability\":\"Persist accepted messages before fanout\",\"out_of_scope\":[\"payments\"],\"assumptions\":[\"authenticated users\"]}"
				}
			}]
		}`))
	}))
	t.Cleanup(server.Close)

	runner := NewDirectRunner(DirectRunnerOptions{
		APIKey:   "test-key",
		Endpoint: server.URL,
		Thinking: "omit",
	})
	err := runner.Run(context.Background(), "Write ONLY `01-requirements.yaml`", agent.RunOptions{
		Model:   "kimi-k2.6",
		WorkDir: dir,
	})
	if err != nil {
		t.Fatalf("running direct stage: %v", err)
	}
	if _, ok := rawRequest["thinking"]; ok {
		t.Fatalf("thinking should be omitted: %#v", rawRequest["thinking"])
	}
}

func TestDirectRunnerCanEnableThinkingBudget(t *testing.T) {
	dir := t.TempDir()
	var rawRequest map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&rawRequest); err != nil {
			t.Fatalf("decoding request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"content": "{\"schema_version\":\"1.0\",\"problem\":\"Design chat\",\"functional_requirements\":[{\"id\":\"FR-001\",\"description\":\"Users can send messages\"}],\"non_functional_requirements\":[{\"id\":\"NFR-001\",\"category\":\"latency\",\"description\":\"Messages should arrive quickly\",\"measurable_target\":\"p95 under 200ms\"}],\"cap_choice\":{\"choice\":\"AP\",\"rationale\":\"Availability matters for chat delivery\"},\"latency_targets\":[{\"operation\":\"send message\",\"target\":\"p95 under 200ms\"}],\"throughput\":\"10000 messages per second\",\"scalability\":\"Scale chat services horizontally by room partition\",\"durability\":\"Persist accepted messages before fanout\",\"out_of_scope\":[\"payments\"],\"assumptions\":[\"authenticated users\"]}"
				}
			}]
		}`))
	}))
	t.Cleanup(server.Close)

	runner := NewDirectRunner(DirectRunnerOptions{
		APIKey:               "test-key",
		Endpoint:             server.URL,
		Thinking:             "enabled",
		ThinkingBudgetTokens: 1024,
	})
	err := runner.Run(context.Background(), "Write ONLY `01-requirements.yaml`", agent.RunOptions{
		Model:   "kimi-k2.6",
		WorkDir: dir,
	})
	if err != nil {
		t.Fatalf("running direct stage: %v", err)
	}
	thinking, ok := rawRequest["thinking"].(map[string]any)
	if !ok {
		t.Fatalf("thinking = %#v, want object", rawRequest["thinking"])
	}
	if thinking["type"] != "enabled" {
		t.Fatalf("thinking.type = %#v, want enabled", thinking["type"])
	}
	if thinking["budget_tokens"] != float64(1024) {
		t.Fatalf("thinking.budget_tokens = %#v, want 1024", thinking["budget_tokens"])
	}
}

func TestDirectRunnerDefaultsEnabledThinkingBudget(t *testing.T) {
	dir := t.TempDir()
	var rawRequest map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&rawRequest); err != nil {
			t.Fatalf("decoding request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"content": "{\"schema_version\":\"1.0\",\"problem\":\"Design chat\",\"functional_requirements\":[{\"id\":\"FR-001\",\"description\":\"Users can send messages\"}],\"non_functional_requirements\":[{\"id\":\"NFR-001\",\"category\":\"latency\",\"description\":\"Messages should arrive quickly\",\"measurable_target\":\"p95 under 200ms\"}],\"cap_choice\":{\"choice\":\"AP\",\"rationale\":\"Availability matters for chat delivery\"},\"latency_targets\":[{\"operation\":\"send message\",\"target\":\"p95 under 200ms\"}],\"throughput\":\"10000 messages per second\",\"scalability\":\"Scale chat services horizontally by room partition\",\"durability\":\"Persist accepted messages before fanout\",\"out_of_scope\":[\"payments\"],\"assumptions\":[\"authenticated users\"]}"
				}
			}]
		}`))
	}))
	t.Cleanup(server.Close)

	runner := NewDirectRunner(DirectRunnerOptions{
		APIKey:   "test-key",
		Endpoint: server.URL,
		Thinking: "enabled",
	})
	err := runner.Run(context.Background(), "Write ONLY `01-requirements.yaml`", agent.RunOptions{
		Model:   "kimi-k2.6",
		WorkDir: dir,
	})
	if err != nil {
		t.Fatalf("running direct stage: %v", err)
	}
	thinking, ok := rawRequest["thinking"].(map[string]any)
	if !ok {
		t.Fatalf("thinking = %#v, want object", rawRequest["thinking"])
	}
	if thinking["budget_tokens"] != float64(config.DefaultDirectThinkingBudgetTokens) {
		t.Fatalf("thinking.budget_tokens = %#v, want %d", thinking["budget_tokens"], config.DefaultDirectThinkingBudgetTokens)
	}
}

func TestDirectRunnerNormalizesProviderPrefixedModelForAPI(t *testing.T) {
	dir := t.TempDir()
	var request directChatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decoding request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"content": "{\"schema_version\":\"1.0\",\"problem\":\"Design chat\",\"functional_requirements\":[{\"id\":\"FR-001\",\"description\":\"Users can send messages\"}],\"non_functional_requirements\":[{\"id\":\"NFR-001\",\"category\":\"latency\",\"description\":\"Messages should arrive quickly\",\"measurable_target\":\"p95 under 200ms\"}],\"cap_choice\":{\"choice\":\"AP\",\"rationale\":\"Availability matters for chat delivery\"},\"latency_targets\":[{\"operation\":\"send message\",\"target\":\"p95 under 200ms\"}],\"throughput\":\"10000 messages per second\",\"scalability\":\"Scale chat services horizontally by room partition\",\"durability\":\"Persist accepted messages before fanout\",\"out_of_scope\":[\"payments\"],\"assumptions\":[\"authenticated users\"]}"
				}
			}]
		}`))
	}))
	t.Cleanup(server.Close)

	runner := NewDirectRunner(DirectRunnerOptions{
		APIKey:   "test-key",
		Endpoint: server.URL,
	})
	err := runner.Run(context.Background(), "Write ONLY `01-requirements.yaml`", agent.RunOptions{
		Model:   "opencode-go/kimi-k2.6",
		WorkDir: dir,
	})
	if err != nil {
		t.Fatalf("running direct stage: %v", err)
	}
	if request.Model != "kimi-k2.6" {
		t.Fatalf("model = %q, want kimi-k2.6", request.Model)
	}
}

func TestDirectRunnerRejectsUnsupportedJSONSchemaModelBeforeRequest(t *testing.T) {
	dir := t.TempDir()
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	t.Cleanup(server.Close)

	runner := NewDirectRunner(DirectRunnerOptions{
		APIKey:   "test-key",
		Endpoint: server.URL,
	})
	err := runner.Run(context.Background(), "Write ONLY `01-requirements.yaml`", agent.RunOptions{
		Model:   "opencode/gpt-5.5",
		WorkDir: dir,
	})
	if err == nil {
		t.Fatal("expected unsupported model error")
	}
	if called {
		t.Fatal("unsupported model should fail before calling direct endpoint")
	}
	if !strings.Contains(err.Error(), "does not support OpenCode Go response_format json_schema") {
		t.Fatalf("error %q missing unsupported model guidance", err)
	}
}

func TestDirectRunnerLoadsAPIKeyFromDotEnv(t *testing.T) {
	clearDirectAPIKeyEnv(t)
	t.Chdir(t.TempDir())
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("OPENCODE_GO_API_KEY=dotenv-key\n"), 0o600); err != nil {
		t.Fatalf("writing .env: %v", err)
	}

	key, err := DirectRunnerAPIKey("", dir)
	if err != nil {
		t.Fatalf("loading API key: %v", err)
	}
	if key != "dotenv-key" {
		t.Fatalf("key = %q, want dotenv-key", key)
	}
}

func TestDirectRunnerLoadsAPIKeyFromSecretsYAML(t *testing.T) {
	clearDirectAPIKeyEnv(t)
	t.Chdir(t.TempDir())
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	if err := config.SaveSecrets(&config.Secrets{OpenCodeGoAPIKey: "saved-key"}, config.DefaultSecretsPath()); err != nil {
		t.Fatalf("saving secrets: %v", err)
	}

	key, err := DirectRunnerAPIKey("", t.TempDir())
	if err != nil {
		t.Fatalf("loading API key: %v", err)
	}
	if key != "saved-key" {
		t.Fatalf("key = %q, want saved-key", key)
	}
}

func TestDirectRunnerDotEnvWinsOverSecretsYAML(t *testing.T) {
	clearDirectAPIKeyEnv(t)
	t.Chdir(t.TempDir())
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	if err := config.SaveSecrets(&config.Secrets{OpenCodeGoAPIKey: "saved-key"}, config.DefaultSecretsPath()); err != nil {
		t.Fatalf("saving secrets: %v", err)
	}
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("OPENCODE_GO_API_KEY=dotenv-key\n"), 0o600); err != nil {
		t.Fatalf("writing .env: %v", err)
	}

	key, err := DirectRunnerAPIKey("", dir)
	if err != nil {
		t.Fatalf("loading API key: %v", err)
	}
	if key != "dotenv-key" {
		t.Fatalf("key = %q, want dotenv-key", key)
	}
}

func clearDirectAPIKeyEnv(t *testing.T) {
	t.Helper()
	t.Setenv("OPENCODE_GO_API_KEY", "")
	t.Setenv("OPENCODE_ZEN_API_KEY", "")
	t.Setenv("OPENCODE_API_KEY", "")
}

func TestDirectResponseContentReturnsRetryableErrorForLengthFinish(t *testing.T) {
	_, err := directResponseContent([]byte(`{
		"choices": [{
			"finish_reason": "length",
			"message": {
				"role": "assistant",
				"content": null,
				"reasoning": "valid yaml was emitted in the wrong provider field"
			}
		}]
	}`))
	if err == nil {
		t.Fatal("expected retryable empty content error")
	}
	var retryable RetryableRunError
	if !errors.As(err, &retryable) {
		t.Fatalf("error %T is not retryable: %v", err, err)
	}
	if !strings.Contains(err.Error(), "finish_reason length") {
		t.Fatalf("error %q does not explain length finish", err)
	}
}

func TestDirectRunnerTimeoutErrorIsRetryable(t *testing.T) {
	err := directTransportError(&url.Error{
		Op:  "Post",
		URL: "https://opencode.ai/zen/go/v1/chat/completions",
		Err: timeoutError{},
	})
	if err == nil {
		t.Fatal("expected transport error")
	}
	var retryable RetryableRunError
	if !errors.As(err, &retryable) {
		t.Fatalf("timeout error should be retryable: %v", err)
	}
}

func TestDirectRunnerTruncatedArtifactJSONIsRetryable(t *testing.T) {
	dir := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"content": "{\"schema_version\":\"1.0\""
				}
			}]
		}`))
	}))
	t.Cleanup(server.Close)

	runner := NewDirectRunner(DirectRunnerOptions{
		APIKey:   "test-key",
		Endpoint: server.URL,
	})
	err := runner.Run(context.Background(), "Write ONLY `01-requirements.yaml`", agent.RunOptions{
		Model:   "kimi-k2.6",
		WorkDir: dir,
	})
	if err == nil {
		t.Fatal("expected truncated artifact JSON error")
	}
	var retryable RetryableRunError
	if !errors.As(err, &retryable) {
		t.Fatalf("truncated artifact JSON should be retryable: %v", err)
	}
}

func TestDirectRunnerCanonicalizesSchemaVersion(t *testing.T) {
	dir := t.TempDir()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"content": "{\"schema_version\":\"v1\",\"problem\":\"Design chat\",\"functional_requirements\":[{\"id\":\"FR-001\",\"description\":\"Users can save links\"}],\"non_functional_requirements\":[{\"id\":\"NFR-001\",\"category\":\"latency\",\"description\":\"Search is fast\",\"measurable_target\":\"p95 under 200 ms\"}],\"cap_choice\":{\"choice\":\"AP\",\"rationale\":\"Availability matters\"},\"latency_targets\":[{\"operation\":\"search\",\"target\":\"p95 under 200 ms\"}],\"throughput\":\"1000 requests per second\",\"scalability\":\"Scale horizontally\",\"durability\":\"Replicate data\",\"out_of_scope\":[\"billing\"],\"assumptions\":[\"authenticated users\"]}"
				}
			}]
		}`))
	}))
	t.Cleanup(server.Close)

	runner := NewDirectRunner(DirectRunnerOptions{
		APIKey:   "test-key",
		Endpoint: server.URL,
	})
	err := runner.Run(context.Background(), "Write ONLY `01-requirements.yaml`", agent.RunOptions{
		Model:   "kimi-k2.6",
		WorkDir: dir,
	})
	if err != nil {
		t.Fatalf("running direct stage: %v", err)
	}
	assertWorkflowFileContains(t, filepath.Join(dir, arcagent.RequirementsFilename), "schema_version: \"1.0\"")
}

func TestDirectSchemaConstrainsSchemaVersion(t *testing.T) {
	schema := directSchemaForArtifact(arcagent.RequirementsFilename)
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema properties = %T, want map[string]any", schema["properties"])
	}
	schemaVersion, ok := properties["schema_version"].(map[string]any)
	if !ok {
		t.Fatalf("schema_version schema = %T, want map[string]any", properties["schema_version"])
	}
	enum, ok := schemaVersion["enum"].([]string)
	if !ok || len(enum) != 1 || enum[0] != "1.0" {
		t.Fatalf("schema_version enum = %#v, want [1.0]", schemaVersion["enum"])
	}
}

type timeoutError struct{}

func (timeoutError) Error() string {
	return "context deadline exceeded (Client.Timeout exceeded while awaiting headers)"
}
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

var _ net.Error = timeoutError{}

func TestAppendDirectRequestLogWritesMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attempt.log")
	appendDirectRequestLog(path, directRequestLogEntry{
		Endpoint:    "https://opencode.ai/zen/go/v1/chat/completions?secret=nope",
		Model:       "kimi-k2.6",
		MaxTokens:   12000,
		Thinking:    "disabled",
		HTTPTimeout: 5 * time.Minute,
		RequestSize: 42,
		PromptSize:  21,
	})

	assertWorkflowFileContains(t, path, "direct request:")
	assertWorkflowFileContains(t, path, "endpoint: https://opencode.ai/zen/go/v1/chat/completions")
	assertWorkflowFileContains(t, path, "model: kimi-k2.6")
	assertWorkflowFileContains(t, path, "thinking: disabled")
	assertWorkflowFileContains(t, path, "http_timeout: 5m0s")
	assertWorkflowFileContains(t, path, "request_bytes: 42")
}
