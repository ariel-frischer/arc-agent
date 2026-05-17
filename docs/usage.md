# Usage Guide

This guide covers the supported `arc-agent` CLI workflow for generating,
validating, and rendering system design workspaces.

## Prerequisites

The installer provides only the `arc-agent` binary. Add the dependencies that
match your runner and output formats:

| Tool | Use case | Install or check | Notes |
|---|---|---|---|
| OpenCode, Codex, or Claude Code CLI | `arc-agent new` auto-fallbacks to `--runner agent`; `--agentic` forces it. | `arc-agent agent doctor` | OpenCode is the default provider. Use `--agent opencode|codex|claude` or config `agent:` to switch. |
| OpenCode Go API key | Default `arc-agent new` uses direct mode when the key and model support strict schemas; `--direct` or `--runner direct` forces it. | `arc-agent config set opencode_go_api_key ...`, paste when prompted on first direct run, or set `OPENCODE_GO_API_KEY`. | Direct mode bypasses provider CLI sessions and writes canonical YAML from strict JSON schema responses. |
| `mmdc` from Mermaid CLI | Strict Mermaid validation, workflow diagram validation, `render --format svg`, `render --format png`, and higher-fidelity Excalidraw layout. | `npm install -g @mermaid-js/mermaid-cli` | This is the Node `@mermaid-js/mermaid-cli` package. `validate --no-mermaid` skips only the external Mermaid parser. |
| `excalirender` | `render --format excalidraw-png`, `render --format excalidraw-svg`, and `new --render-excalidraw` PNG export. | `curl -fsSL https://raw.githubusercontent.com/JonRC/excalirender/main/install.sh \| sh` | Not needed for `markdown`, `mermaid`, or editable `diagram.excalidraw` output. |

`arc-agent new` uses `--runner auto` by default. Auto chooses the direct
OpenCode Go structured-output runner when an API key is available and the
effective model supports strict `response_format: json_schema` output. With no
configured model, auto uses direct model `opencode-go/kimi-k2.6`. If no key is available,
or the selected model is not supported by direct mode, auto falls back to the
agent runner and prints the reason.

The agent runner shells out to a provider CLI in non-interactive mode. The
default provider is OpenCode:

```bash
opencode run --dir <workspace> -m opencode/minimax-m2.5-free "<prompt>"
```

Supported providers are `opencode`, `codex`, and `claude`. Codex uses
`codex exec --json` by default and arc-agent formats the JSONL event stream
into compact agent messages, command summaries, file changes, reasoning
summaries, and useful tool labels. Set `codex_output.mode: full` to preserve
Codex's native transcript. Claude Code uses `claude -p --output-format
stream-json --verbose` and formats that stream with `claude-clean` parser
defaults compatible with autospec's `cclean` settings. Set `cclean.style: raw`
to preserve Claude's native JSONL transcript.

Install the selected provider CLI and verify the configured model before
running a full workflow:

```bash
arc-agent agent doctor
```

Use `--agent opencode|codex|claude` or config `agent:` to select a provider. If
you need to run the provider through a wrapper, set `agent_command` in config or
set `ARC_AGENT_COMMAND`. The same command is used by `agent doctor`,
`agent run`, and `arc-agent new`.

Use `--runner direct` or `--direct` to bypass provider CLI sessions and call
OpenCode Go's structured-output API for each generated stage:

```bash
arc-agent config set opencode_go_api_key ...
arc-agent new "Design a URL shortener like Bitly" --direct
```

Direct mode sends the same stage prompts with a JSON schema response format,
decodes the returned JSON into the artifact structs, writes canonical YAML, and
then uses the same local validation, repair, resume, and render flow as the
agent runner. It currently supports OpenCode Go chat-completions models known to
honor strict schema output. Prefer the default `opencode-go/kimi-k2.6`; use `--runner auto`
for agent fallback, or force `--runner agent`/`--agentic` for models that reject
`response_format` or do not reliably fill required fields. Explicit direct mode
fails before stage execution when the selected model is unsupported. If no API
key is configured during a direct run, `arc-agent` prompts for the key, saves it
as `opencode_go_api_key` in `~/.config/arc-agent/secrets.yaml`, and reports
where it was saved. Environment variables such as `OPENCODE_GO_API_KEY` still
work for one-off or CI runs.
Kimi thinking control defaults to `direct_thinking: disabled` and can be set to
`enabled` or `omit`; when enabled, `direct_thinking_budget_tokens` is sent as
`thinking.budget_tokens` and defaults to 4096 when omitted.
See [Direct Mode](direct-mode.md) for supported OpenCode Go model ids and notes
on Codex/Claude structured-output alternatives.

Workflow generation maps permission profiles onto provider flags. With the
default `agent_context_scope: workspace`, provider CLI runs execute from an
isolated temp copy of the selected `--out` workspace and copy only the current
stage artifact back. OpenCode also receives per-run permissions through
`OPENCODE_CONFIG_CONTENT`; it does not write `opencode.json` into generated
workspaces. Codex uses `--sandbox workspace-write`, non-interactive approval
config, sandbox network access when web is allowed, `--skip-git-repo-check`,
and `--ephemeral` for workspace-scoped runs. Claude uses `--permission-mode
bypassPermissions`, per-run sandbox `--settings`, `--setting-sources
project,local`, strict empty MCP config, disabled slash commands, a small
built-in tool list, and `--no-session-persistence` inside the isolated
workspace. Each isolated workspace includes a workspace-local `arc-agent`
helper on `PATH` so prompts can validate artifacts without reading the caller
repository.
See [Agent Sandboxing](agent-sandboxing.md) for the provider-by-provider
support matrix and fallback behavior.

Mermaid syntax validation uses `mmdc` from Mermaid CLI. Install it when you want
`arc-agent validate` and workflow stages to catch Mermaid parse errors:

```bash
npm install -g @mermaid-js/mermaid-cli
```

If `mmdc` is missing, validation fails explicitly with an installation hint.
Use `arc-agent validate --no-mermaid <path>` only when you need to bypass the
Mermaid CLI parser; YAML schema and cross-artifact reference validation still
run.

## Generate a Workspace

```bash
arc-agent new "Design a URL shortener like Bitly"
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly
```

Without `--out`, the workspace path is `designs/<slug>`. Short prompts use the
full prompt slug, while longer prompts use up to three meaningful words plus a
short deterministic hash, for example `designs/url-shortener-bitly-8811d792`.

Useful generation flags:

| Flag | Default | Purpose |
|---|---:|---|
| `--out` | config `output_dir/<slug>` or `designs/<slug>` | Workspace directory. |
| `--runner` | `auto` | Workflow runner: `auto`, `agent` provider CLI sessions, or `direct` OpenCode Go structured output. |
| `--direct` | `false` | Shorthand for `--runner direct`; defaults the model to `opencode-go/kimi-k2.6` when no model is configured. |
| `--agentic` | `false` | Shorthand for `--runner agent`; can be combined with `--agent opencode\|codex\|claude`. |
| `--agent` | config or `opencode` | Provider: `opencode`, `codex`, or `claude`. |
| `--model` | config, `opencode/minimax-m2.5-free`, or `opencode-go/kimi-k2.6` in direct mode | Provider or direct model. |
| `--repair-model` | config `repair_model` or effective `--model` | Provider model for validation repair attempts. |
| `--max-steps` | config or `50` | Prompt-level step budget per generated stage. |
| `--max-retries` | `4` in direct mode unless the flag is set; config or `2` in agent mode | Retry attempts after validation or retryable provider failures. |
| `--deep-dives` | config or `false` | Include `05-deep-dives.yaml` before the diagram stage. |
| `--agent-output` | config or `true` | Stream provider stdout and stderr. |
| `--quiet` | `false` | Alias for `--agent-output=false`; explicit `--agent-output` wins if both are supplied. |
| `--timeout` | config or `30m` | Maximum total workflow runtime. |
| `--agent-permissions` | config or `full` | Permission profile: `restricted`, `workspace`, or `full`. |
| `--agent-read-scope` | profile default | Read scope override: `workspace`, `repo`, or `all`. |
| `--agent-write-scope` | profile default | Write scope override: `artifact`, `workspace`, `repo`, or `all`. |
| `--agent-context-scope` | config or `workspace` | Project context scope: `workspace` stops provider VCS/project discovery above the generated workspace; `cwd` preserves caller repository context. |
| `--agent-bash` | profile default | Bash permission override: `deny`, `ask`, or `allow`. |
| `--agent-web` | profile default | Web fetch/search permission override: `deny`, `ask`, or `allow`. |
| `--json` | `false` | With `--dry-run`, print the plan as structured JSON. |

Permission profiles:

| Profile | Effective access |
|---|---|
| `restricted` | Read the generated workspace, write only the current stage artifact, deny bash, deny web, deny external directories. |
| `workspace` | Read/write the generated workspace, allow file listing/searching there, ask before bash, deny web and external directories. |
| `full` | Allow broad bash/web permissions. In the default workspace context, file access is clamped to the isolated `--out` workspace; with `--agent-context-scope cwd`, provider full-access/bypass flags preserve caller repository context. |

All `arc-agent new` agent providers default to `full` when no
`--agent-permissions` flag or config `agent_permissions` value is set. Pass
`--agent-permissions restricted` or set `agent_permissions: restricted` for the
older minimized policy.

Use `--dry-run` to inspect the plan without creating generated artifacts:

```bash
arc-agent new "Design a URL shortener like Bitly" --dry-run
arc-agent new "Design a URL shortener like Bitly" --dry-run --json
```

The dry run prints the workspace path, effective generation model, repair model,
retry policy, timeout, effective permission policy, stage order, dependencies,
and generated artifact paths.

Successful generation runs end with a `SUMMARY:` block showing the workspace
directory, files written during the run, stage count, total retries, and total
validation errors that triggered repair attempts.

## Resume and Restart

Each workspace has an `arc.yaml` manifest that tracks stage status and artifact
paths. When rerun against an existing workspace, `arc-agent new` loads the
manifest, validates completed generated artifacts, and resumes at the first
pending, running, failed, or invalid generated stage.

```bash
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly
```

Use `--from-stage` when you intentionally fixed a prior artifact and want to
resume from a specific generated stage:

```bash
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly --from-stage api
```

Valid resume stages are:

```text
requirements
entities
api
high-level-design
deep-dives
diagram
```

`--from-stage` validates all required prior dependencies before running. Use
`--restart` when you want to overwrite workflow state and regenerate from
requirements:

```bash
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly --restart
```

## New Render Outputs

After the generated stages complete, `arc-agent new` always renders `DESIGN.md`
and `diagram.mmd`. Excalidraw export is opt-in:

```bash
arc-agent new "Design a URL shortener like Bitly" --render-excalidraw
```

Set `new_render_excalidraw: true` in config to make that the default for new
workflows. When enabled, `arc-agent new` writes `diagram.excalidraw` with the Go
converter and exports `diagram.excalidraw.png` through `excalirender`.
`excalidraw_theme`, `excalidraw_exporter`, `excalidraw_export_command`, and
`excalidraw_export_scale` apply to this automatic export.

## Validate

Validation is deterministic and agent-free. It checks YAML syntax, artifact
schema rules, cross-artifact references, stage order, stage status, and Mermaid
syntax where Mermaid content is present.

```bash
arc-agent validate designs/bitly
arc-agent validate designs/bitly/01-requirements.yaml
arc-agent validate designs/bitly/diagram.mmd
arc-agent validate --no-mermaid designs/bitly
arc-agent validate --json designs/bitly
```

Workspace validation requires every source artifact listed by `arc.yaml` to be
present and complete. A workspace generated without `--deep-dives` does not need
`05-deep-dives.yaml`.
By default, Mermaid syntax validation is strict and fails when `mmdc` is missing
or reports a parse error. `--no-mermaid` skips only that external Mermaid CLI
parse step. Use `--json` to emit a stable report with `path`, `valid`, and
structured result entries. Failed entries include the artifact path and, where
available, `field`, `expected`, and `hint` values so humans and repair agents
can fix the specific schema or cross-artifact reference issue. Invalid
validation still exits non-zero.

## Render

Rendering validates source artifacts first, then writes deterministic output:

```bash
arc-agent render designs/bitly
arc-agent render designs/bitly --format markdown
arc-agent render designs/bitly --format mermaid
arc-agent render designs/bitly --format svg,png,excalidraw
arc-agent render designs/bitly --format excalidraw --excalidraw-theme dark
arc-agent render designs/bitly --json
```

Formats:

| Format | Output |
|---|---|
| `markdown` | `DESIGN.md` |
| `mermaid` | `diagram.mmd` |
| `svg` | `diagram.svg` rendered with `mmdc` |
| `png` | `diagram.png` rendered with `mmdc` |
| `excalidraw` | `diagram.excalidraw` rendered from Mermaid SVG geometry when `mmdc` is available, with pure-Go fallback |
| `excalidraw-svg` | `diagram.excalidraw.svg` exported from `diagram.excalidraw` with `excalirender` |
| `excalidraw-png` | `diagram.excalidraw.png` exported from `diagram.excalidraw` with `excalirender` |
| `all` | Both outputs. |

Use comma-separated formats to render multiple optional outputs in one command.
Set `render_formats` in config to change what `arc-agent render <workspace>`
writes by default. Excalidraw renders use the dark theme by default; set
`excalidraw_theme: light` in config, or pass `--excalidraw-theme light`, for
light Excalidraw scenes. Use `--json` to
emit the workspace, effective format, and rendered file list.

When `mmdc` is on `PATH`, Excalidraw rendering reuses Mermaid's SVG node
positions, edge paths, and label positions before writing editable Excalidraw
elements. If SVG rendering or parsing fails, arc-agent falls back to its
deterministic Go converter for the supported `flowchart LR` subset.

Excalidraw image export is optional and uses
[`excalirender`](https://github.com/JonRC/excalirender). Install it when you
want `excalidraw-png` or `excalidraw-svg` outputs:

```bash
curl -fsSL https://raw.githubusercontent.com/JonRC/excalirender/main/install.sh | sh
arc-agent render designs/bitly --format excalidraw,excalidraw-png,excalidraw-svg
```

To auto-run Excalidraw image export by default, include the image formats in
config:

```yaml
render_formats:
  - markdown
  - mermaid
  - excalidraw
  - excalidraw-png
  - excalidraw-svg
excalidraw_theme: dark
excalidraw_exporter: excalirender
excalidraw_export_scale: 2
```

Disable image export by omitting `excalidraw-png`/`excalidraw-svg` from
`render_formats`, or pass `--excalidraw-exporter none` to reject those formats
explicitly. Use `--excalidraw-export-command /path/to/excalirender` when the
binary is not on `PATH`.

Rendered files are derived from validated YAML, so stale rendered output cannot
block regeneration.

## Troubleshooting

Use the low-level agent command to isolate provider issues:

```bash
arc-agent agent doctor
arc-agent agent run "Design a URL shortener like Bitly" --dry-run --max-steps 3
arc-agent agent run "Design a URL shortener like Bitly" --dry-run --agent codex
arc-agent agent run "Design a URL shortener like Bitly" --max-steps 3
```

`agent doctor` checks the configured OpenCode runner and optional render
dependencies. It lists always-available render formats (`markdown`, `mermaid`,
and `excalidraw`) plus `mmdc` and `excalirender` status. Missing tools include
the formats they enable and an install hint. Available tools include a version
when their `--version` command succeeds.

If a workflow stops after repair is exhausted:

1. Run `arc-agent validate <workspace>` or validate the failed artifact directly.
2. Fix the reported YAML, reference, or Mermaid error.
3. Resume with `arc-agent new --out <workspace> --from-stage <stage>`.

For configuration defaults, edit `~/.config/arc-agent/config.yaml`:

```yaml
agent: opencode
# Deprecated alias still accepted when agent is omitted.
agent_preset: opencode
agent_command: opencode
model: opencode/minimax-m2.5-free
repair_model:
max_steps: 50
max_retries: 4
# Optional default only for arc-agent agent run.
# workdir: /path/to/workspace
timeout: 30m
deep_dives: false
output_dir: designs
agent_output: true
cclean:
  verbose: false
  line_numbers: false
  style: default
codex_output:
  mode: compact
  max_lines_per_message: 40
  color: true
agent_permissions: full
agent_read_scope: all
agent_write_scope: all
agent_context_scope: workspace
agent_bash: allow
agent_web: allow
```

To use a different config file, set `ARC_AGENT_CONFIG=/path/to/config.yaml` or
pass `--config /path/to/config.yaml` before the subcommand. The CLI flag wins
over `ARC_AGENT_CONFIG`, which wins over the default path. To override only the
provider, set `ARC_AGENT_AGENT=codex` or `agent: codex`. To override only the
executable, set `ARC_AGENT_COMMAND=/path/to/provider-wrapper`.
To override only `agent run` defaults, set `ARC_AGENT_WORKDIR` or
`ARC_AGENT_TIMEOUT`. Permission defaults can also come from
`ARC_AGENT_PERMISSIONS`, `ARC_AGENT_READ_SCOPE`, `ARC_AGENT_WRITE_SCOPE`,
`ARC_AGENT_CONTEXT_SCOPE`, `ARC_AGENT_BASH`, and `ARC_AGENT_WEB`. Claude stream
formatting can also come from `ARC_AGENT_CCLEAN_VERBOSE`,
`ARC_AGENT_CCLEAN_LINE_NUMBERS`, and `ARC_AGENT_CCLEAN_STYLE`. CLI flags still
take precedence over config and environment values.
