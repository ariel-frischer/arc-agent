# Direct Mode

`arc-agent new --direct` bypasses provider CLI sessions and sends each workflow
stage prompt to the OpenCode Go structured-output API. It is useful when you want
schema-first artifact generation without a coding-agent tool loop.

Direct mode is intentionally different from `--runner agent`:

- It makes one HTTP request per stage to OpenCode Go.
- It sends `response_format: { "type": "json_schema", ... }`.
- It decodes the returned JSON into arc-agent artifact structs.
- It writes canonical YAML and then runs the same local validation, repair,
  resume, and render flow used by agent mode.

The implementation lives in
[`internal/workflow/direct_runner.go`](../internal/workflow/direct_runner.go).

## Usage

```bash
arc-agent new "Design a URL shortener like Bitly" --direct
```

If arc-agent does not already have an OpenCode Go API key, it prompts for one
and saves it for future runs. `--direct` is shorthand for `--runner direct`.
When no model is configured, direct mode defaults to `opencode-go/kimi-k2.6`.

`arc-agent new` defaults to `--runner auto`, which selects direct mode when an
OpenCode Go API key is available and the effective model supports strict JSON
schema output. If auto cannot use direct mode, it falls back to the agent runner
and prints the reason. Explicit `--runner direct` and `--direct` fail before
stage execution when the selected model is not supported; use `--runner agent`
or `--agentic` when you intentionally want provider CLI behavior.

Direct mode uses at least four retry attempts per stage unless `--max-retries`
is supplied for that invocation. Those attempts cover both local validation
repair and retryable provider failures such as 429/5xx responses, HTTP
timeouts, empty responses, and truncated JSON. Direct HTTP requests use the
workflow `--timeout` value when invoked through `arc-agent new`; otherwise the
direct runner falls back to a 10-minute client timeout.

## Authentication

Direct mode requires an OpenCode Go API key. The simplest setup is to run a
first-time init and choose `direct` when prompted:

```bash
arc-agent init
```

For non-interactive setup, pass the init choices as flags:

```bash
arc-agent init --runner direct --agent opencode --model opencode-go/kimi-k2.6 --opencode-go-api-key "$OPENCODE_GO_API_KEY"
```

You can also run a direct workflow once and paste the key when prompted:

```bash
arc-agent new "Design a chat system" --direct
```

arc-agent saves the pasted key to `~/.config/arc-agent/secrets.yaml` as
`opencode_go_api_key`.

To configure it before the first run:

```bash
arc-agent config set opencode_go_api_key ...
```

For one-off or CI runs, set an environment variable instead:

```bash
OPENCODE_GO_API_KEY=... arc-agent new "Design a chat system" --direct
```

arc-agent also accepts `OPENCODE_ZEN_API_KEY`, `OPENCODE_API_KEY`, and `.env`
files in the workspace or current directory.

OpenCode Go is a beta subscription service. OpenCode's docs describe the setup
flow as: sign in to OpenCode Zen, subscribe to Go, copy the API key, connect it
in the OpenCode TUI, and use `/models` to inspect available models. See
[OpenCode Go](https://dev.opencode.ai/docs/go/).

## Supported Models

arc-agent direct mode currently posts to:

```text
https://opencode.ai/zen/go/v1/chat/completions
```

arc-agent only enables direct mode for model ids that have been verified with
OpenCode Go strict JSON schema responses:

| Model | Direct model id |
|---|---|
| Kimi K2.5 | `opencode-go/kimi-k2.5` |
| Kimi K2.6 | `opencode-go/kimi-k2.6` |

The OpenCode CLI lists these under the `opencode-go/` provider, for example
`opencode-go/kimi-k2.6`. arc-agent keeps that explicit provider form in config
and CLI output, then strips the prefix only when sending direct API requests.
Both forms are accepted:

```bash
arc-agent new "Design search" --direct --model kimi-k2.6
arc-agent new "Design search" --direct --model opencode-go/kimi-k2.6
```

OpenCode also exposes `https://opencode.ai/zen/go/v1/models` and endpoint
tables may list additional model ids. Treat those as unsupported by arc-agent
direct mode until they are verified for strict JSON schema responses on the
OpenAI-compatible `/v1/chat/completions` endpoint or arc-agent grows
provider-specific endpoint routing.

## Structured Output Behavior

Direct mode relies on API-level JSON schema output. This is stronger than asking
an agent CLI to write YAML because the model is constrained before the response
is parsed. The local CLI still validates every artifact afterward; direct mode
does not trust the provider response blindly.

For Kimi models, arc-agent sends `max_tokens`, omits `temperature`, and defaults
to `thinking: { "type": "disabled" }`. The thinking control is configurable:

```bash
arc-agent config set direct_thinking disabled
arc-agent config set direct_thinking omit
arc-agent config set direct_thinking enabled
arc-agent config set direct_thinking_budget_tokens 4096
```

`direct_thinking_budget_tokens` is sent as `thinking.budget_tokens` only when
`direct_thinking` is `enabled`. If `direct_thinking` is `enabled` and no budget
is configured, arc-agent sends a 4096-token balanced default. OpenCode Go
accepts Kimi budgets of at least 1024 tokens. Use 1024 for faster probes, 4096
for the default direct structured-artifact path, and 8192 only when you
explicitly want to trade latency and retry risk for potentially deeper output.
Treat this as best-effort: OpenCode issue
[#25001](https://github.com/anomalyco/opencode/issues/25001) and local
arc-agent traces show Kimi K2.6 may still return `message.reasoning` and spend
reasoning tokens even when `thinking.type` is `disabled`.

OpenCode Go accepts separate `max_completion_tokens` and Kimi thinking budgets,
but `max_tokens` is the compatible output limit used by the runner; sending both
token fields is rejected by the provider.

## OpenCode Go Probe Notes

Local probes on May 16, 2026 PT found that Kimi K2.6 is the practical strict
JSON direct model for the current OpenAI-compatible chat-completions runner.
Kimi K2.5 also validates, but is slower and is not the preferred default.

Other OpenCode Go model ids exposed by `/zen/go/v1/models` were not drop-in
chat-completions replacements:

| Model family | Probe result |
|---|---|
| MiniMax M2.5/M2.7 | Structured JSON worked through `/zen/go/v1/messages`, but not as a drop-in `/zen/go/v1/chat/completions` model. Supporting it would need provider-specific endpoint routing. |
| GLM 5/5.1 | Accepted the JSON schema request but returned reasoning-only or length-stopped responses without usable final content. |
| DeepSeek V4 | Rejected `response_format`; no strict JSON mode on the tested path. |
| Qwen 3.x | Accepted strict JSON schema requests, but did not reliably honor required fields or nested schema types. A targeted `qwen3.6-plus` retry produced JSON, but still changed required shapes such as `cap_choice`, latency targets, and scalar types. |
| Mimo / HY3 | Not usable in the local probe due to account balance errors or explicit lack of JSON mode support. |

Kimi K2.6 thinking-budget scoring used three full `arc-agent new --direct`
workflows: feature flags, collaborative editor, and food delivery dispatch. All
scored artifacts validated locally.

| Budget | Feature flag | Collaborative editor | Food dispatch | Avg. score | Runtime profile |
|---:|---:|---:|---:|---:|---|
| 1024 | 35.5/40 | 34.5/40 | 34.5/40 | 34.8 | One retry; food dispatch took 12m35s. |
| 4096 | 36.5/40 | 35.5/40 | 36.0/40 | 36.0 | No retries; 3m52s, 6m17s, 3m55s. |
| 8192 | 35.5/40 | 34.5/40 | 36.0/40 | 35.3 | Three total retries; 6m26s, 7m16s, 13m25s. |

The 4096-token budget produced the best quality/speed balance in this sample.
The 8192-token budget sometimes produced richer details, especially for food
dispatch, but it also triggered high-level-design truncation/EOF retries and
did not improve the average artifact score enough to justify making it the
default.

OpenAI's structured-output docs are a useful reference for the pattern: JSON
schema response formats are intended for cases where the model's final response
must match a schema, while function calling is the better fit when the model is
calling tools. See
[Structured model outputs](https://developers.openai.com/api/docs/guides/structured-outputs).

This distinction matters for arc-agent:

- `--runner direct` is schema-first and does not give the model tools.
- `--runner agent` gives a provider CLI a coding-agent loop and asks it to write
  an artifact file, then arc-agent validates it.

## Codex Structured Output Research

Codex now has CLI-level structured output:

```bash
codex exec "Extract project metadata" \
  --output-schema ./schema.json \
  -o ./project-metadata.json
```

OpenAI documents `codex exec --output-schema` as a way to request a final
response matching a JSON Schema, and `codex exec --json` as a JSONL event stream
for automation. See
[Codex non-interactive mode](https://developers.openai.com/codex/noninteractive.md).

Authentication is also CLI-scoped:

- `codex exec` reuses saved CLI authentication by default.
- API key auth is the recommended automation path.
- ChatGPT-managed auth can be used in trusted CI by preserving Codex's auth
  cache.
- Enterprise Codex access tokens are for trusted non-interactive Codex local
  workflows, not general OpenAI API calls.

OpenAI's auth docs explicitly say general OpenAI API calls should continue to
use Platform API keys. See
[Codex authentication](https://developers.openai.com/codex/auth.md).

Practical conclusion: a Codex schema runner is possible by wrapping
`codex exec --output-schema`, including with saved ChatGPT/Codex CLI auth. That
would still be an agent CLI runner, not the current direct HTTP runner. I did
not find a supported contract for taking Codex ChatGPT OAuth credentials and
using them as bearer auth for arbitrary OpenAI Responses or Chat Completions API
requests from arc-agent.

Put differently: OpenAI structured outputs are available through the OpenAI API,
but that path uses Platform API keys and Platform billing. Codex subscription
auth can produce structured output through `codex exec --output-schema`, but it
is not documented as a general-purpose API credential. Do not build arc-agent
around scraping or reusing `~/.codex/auth.json` tokens for raw API requests; use
the Codex CLI when you want Codex subscription auth, and use Platform API keys
when you want direct OpenAI API calls.

There is also a known Codex CLI caveat: `--output-schema` can shape intermediate
agent messages as well as the final result in JSONL mode. If arc-agent adds a
Codex structured runner, it should consume the explicit final output file from
`-o` rather than the first schema-looking event in `--json`.

Local smoke tests with `codex-cli 0.130.0` showed:

- A self-contained `01-requirements.yaml` prompt produced one final agent
  message, no command execution, and converted cleanly to YAML that passed
  `arc-agent validate`.
- A prompt that asked Codex to inspect
  `pkg/arcagent/testdata/valid/bitly/01-requirements.yaml` used the normal
  agent loop: it read local files with a shell command and emitted multiple
  schema-shaped intermediate messages before the final output file. The final
  `-o` output still validated after writing it as canonical
  `01-requirements.yaml`.
- A self-contained `03-api.yaml` prompt also ran in one turn and validated, but
  only after the JSON Schema encoded arc-agent's enum constraints. A looser
  schema accepted `interface_style` prose that our local validator rejected.

The schema format is stricter than ordinary Go `omitempty` structs. Optional
fields in nested objects should be represented as required nullable properties,
otherwise the OpenAI schema validator can reject the request before generation.

## Claude Structured Output Research

Claude has two relevant structured-output paths.

The Claude Agent SDK supports JSON Schema structured output via `outputFormat`
in TypeScript and `output_format` in Python. The SDK validates the output and
re-prompts on mismatch until the retry limit is reached. See
[Get structured output from agents](https://code.claude.com/docs/en/agent-sdk/structured-outputs.md).

The Claude CLI also supports schema output in non-interactive mode:

```bash
claude -p "Extract the main function names from auth.py" \
  --output-format json \
  --json-schema '{"type":"object","properties":{"functions":{"type":"array","items":{"type":"string"}}},"required":["functions"]}'
```

The JSON response includes the structured data in `structured_output`. See
[Run Claude Code programmatically](https://code.claude.com/docs/en/headless.md).

Claude authentication can be subscription OAuth-backed for CLI and Agent SDK
usage. Claude's docs include `CLAUDE_CODE_OAUTH_TOKEN` for scripts where browser
login is not available, plus `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, and
`apiKeyHelper` for other credential paths. See
[Claude Code authentication](https://code.claude.com/docs/en/authentication.md).

Practical conclusion: a Claude structured runner is possible by wrapping
`claude -p --output-format json --json-schema ...` or by using the Claude Agent
SDK. That can use Claude Code's supported CLI/SDK auth flows, including
subscription OAuth tokens. It is not the same as a provider-agnostic direct HTTP
schema request, and `--bare` mode explicitly skips OAuth and keychain reads.

## Recommended arc-agent Direction

Keep the existing OpenCode Go direct runner as the simple HTTP structured-output
path.

If adding more structured runners, model them separately:

| Candidate | Feasible? | Shape | Main caveat |
|---|---|---|---|
| Codex CLI structured runner | Yes | `codex exec --output-schema` | CLI agent loop, final-output parsing, auth is Codex-scoped. |
| Claude CLI structured runner | Yes | `claude -p --output-format json --json-schema` | CLI agent loop, JSON envelope parsing, OAuth unavailable in `--bare`. |
| Claude Agent SDK runner | Yes | SDK `outputFormat` / `output_format` | New SDK dependency and runtime integration. |
| Codex OAuth as raw OpenAI API bearer | Not supported by public docs | Direct HTTP | Codex auth tokens are for Codex workflows, not general API calls. |
| Claude Code OAuth as raw Anthropic API bearer | Not supported as a stable public contract | Direct HTTP | Official docs support OAuth through Claude Code CLI/SDK, not arbitrary Messages API calls. |

For arc-agent's current artifact generation, a provider-specific structured CLI
runner may be more valuable than trying to reuse private OAuth tokens in raw API
calls. It preserves supported auth behavior while still producing schema-shaped
final output.
