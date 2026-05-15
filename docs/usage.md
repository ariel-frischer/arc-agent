# Usage Guide

This guide covers the supported `arc-agent` CLI workflow for generating,
validating, and rendering system design workspaces.

## Prerequisites

`arc-agent new` shells out to OpenCode in non-interactive run mode:

```bash
opencode run -m opencode/minimax-m2.5-free "<prompt>"
```

Install OpenCode and verify the configured model before running a full workflow:

```bash
arc-agent agent doctor
```

If you need to run OpenCode through a wrapper, set `agent_command` in config or
set `ARC_AGENT_COMMAND`. The same command is used by `agent doctor`,
`agent run`, and `arc-agent new`.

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

Without `--out`, the workspace path is `designs/<slug>`, where the slug is
derived from the prompt.

Useful generation flags:

| Flag | Default | Purpose |
|---|---:|---|
| `--out` | config `output_dir/<slug>` or `designs/<slug>` | Workspace directory. |
| `--model` | config or `opencode/minimax-m2.5-free` | OpenCode model. |
| `--repair-model` | config `repair_model` or effective `--model` | OpenCode model for validation repair attempts. |
| `--max-steps` | config or `50` | Prompt-level step budget per generated stage. |
| `--max-retries` | config or `1` | Repair attempts after validation failure. |
| `--deep-dives` | config or `false` | Include `05-deep-dives.yaml` before the diagram stage. |
| `--agent-output` | config or `true` | Stream OpenCode stdout and stderr. |
| `--quiet` | `false` | Alias for `--agent-output=false`; explicit `--agent-output` wins if both are supplied. |
| `--timeout` | config or `30m` | Maximum total workflow runtime. |
| `--json` | `false` | With `--dry-run`, print the plan as structured JSON. |

Use `--dry-run` to inspect the plan without creating generated artifacts:

```bash
arc-agent new "Design a URL shortener like Bitly" --dry-run
arc-agent new "Design a URL shortener like Bitly" --dry-run --json
```

The dry run prints the workspace path, effective generation model, repair model,
retry policy, timeout, stage order, dependencies, and generated artifact paths.

Successful generation runs end with a `summary:` block showing the workspace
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
structured result entries. Invalid validation still exits non-zero.

## Render

Rendering validates source artifacts first, then writes deterministic output:

```bash
arc-agent render designs/bitly
arc-agent render designs/bitly --format markdown
arc-agent render designs/bitly --format mermaid
arc-agent render designs/bitly --format svg,png,excalidraw
arc-agent render designs/bitly --json
```

Formats:

| Format | Output |
|---|---|
| `markdown` | `DESIGN.md` |
| `mermaid` | `diagram.mmd` |
| `svg` | `diagram.svg` rendered with `mmdc` |
| `png` | `diagram.png` rendered with `mmdc` |
| `excalidraw` | `diagram.excalidraw` rendered directly from the canonical Mermaid subset |
| `all` | Both outputs. |

Use comma-separated formats to render multiple optional outputs in one command.
Set `render_formats` in config to change what `arc-agent render <workspace>`
writes by default. Use `--json` to emit the workspace, effective format, and
rendered file list.

Rendered files are derived from validated YAML, so stale rendered output cannot
block regeneration.

## Troubleshooting

Use the low-level agent command to isolate OpenCode issues:

```bash
arc-agent agent run "Design a URL shortener like Bitly" --dry-run --max-steps 3
arc-agent agent run "Design a URL shortener like Bitly" --max-steps 3
```

If a workflow stops after repair is exhausted:

1. Run `arc-agent validate <workspace>` or validate the failed artifact directly.
2. Fix the reported YAML, reference, or Mermaid error.
3. Resume with `arc-agent new --out <workspace> --from-stage <stage>`.

For configuration defaults, edit `~/.config/arc-agent/config.yaml`:

```yaml
agent_preset: opencode
agent_command: opencode
model: opencode/minimax-m2.5-free
repair_model:
max_steps: 50
max_retries: 2
# Optional default only for arc-agent agent run.
# workdir: /path/to/workspace
timeout: 30m
deep_dives: false
output_dir: designs
agent_output: true
```

To use a different config file, set `ARC_AGENT_CONFIG=/path/to/config.yaml` or
pass `--config /path/to/config.yaml` before the subcommand. The CLI flag wins
over `ARC_AGENT_CONFIG`, which wins over the default path. To override only the
executable, set `ARC_AGENT_COMMAND=/path/to/opencode-wrapper`.
To override only `agent run` defaults, set `ARC_AGENT_WORKDIR` or
`ARC_AGENT_TIMEOUT`. CLI flags still take precedence over config and
environment values.
