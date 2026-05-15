<div align="center">

**arc-agent**

Software engineering system design CLI that generates validated architecture docs and Mermaid diagrams
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

</div>

## Install

**Go install**:

```bash
go install gitlab.com/ariel-frischer/arc-agent/cmd/arc-agent@latest
```

**Go get** (library):

```bash
go get gitlab.com/ariel-frischer/arc-agent
```

**From source**:

```bash
git clone https://gitlab.com/ariel-frischer/arc-agent.git
cd arc-agent
make bin             # Binary at bin/arc-agent
make install-global  # Install globally to GOPATH/bin
```

Mermaid syntax validation requires `mmdc` from Mermaid CLI:

```bash
npm install -g @mermaid-js/mermaid-cli
```

## Usage

```bash
arc-agent --help
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly
arc-agent new "Design a URL shortener like Bitly" --dry-run
arc-agent inspect designs/bitly
arc-agent validate designs/bitly
arc-agent render designs/bitly --format all
arc-agent benchmark evaluate --no-mermaid
arc-agent agent doctor
arc-agent agent run "Design a URL shortener like Bitly" --dry-run --max-steps 3
```

By default, `arc-agent` uses OpenCode in non-interactive run mode:

```bash
opencode run --dir <workspace> -m opencode/minimax-m2.5-free "<prompt>"
```

Each workflow run sets both the process working directory and OpenCode `--dir`
to the generated workspace, injects a prompt-level step budget, and passes
per-run OpenCode permissions through `OPENCODE_CONFIG_CONTENT`. The current
default is 50 steps. Set `agent_command` in config or `ARC_AGENT_COMMAND` to run
an OpenCode-compatible wrapper instead of the default `opencode` executable.

## Design Workflow

`arc-agent new` creates an explicit `arc.yaml` manifest, then runs each design
stage as a separate non-interactive OpenCode session. Each generated YAML
artifact is validated by the CLI before the next stage starts, and each stage
prompt instructs the agent to run `arc-agent validate <artifact>` before
claiming completion. Diagram validation also parses Mermaid with `mmdc`. Invalid
stage output gets two repair attempts by default, using the validation errors as
repair context.

```bash
arc-agent new "Design a URL shortener like Bitly"
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly
arc-agent new "Design a URL shortener like Bitly" --model opencode/minimax-m2.5-free --max-steps 50
arc-agent new "Design a URL shortener like Bitly" --model fast-model --repair-model strong-model
arc-agent new "Design a URL shortener like Bitly" --max-retries 0
arc-agent new "Design a URL shortener like Bitly" --deep-dives
arc-agent new "Design a URL shortener like Bitly" --render-excalidraw
arc-agent new "Design a URL shortener like Bitly" --quiet
arc-agent new "Design a URL shortener like Bitly" --agent-permissions workspace
arc-agent new "Design a URL shortener like Bitly" --agent-permissions full --agent-web deny
```

If `--out` is omitted, the workspace is created at `designs/<slug>` derived from
the prompt, or at `<output_dir>/<slug>` when `output_dir` is configured. If
workflow flags are omitted, `arc-agent` uses the selected config file when
present, then falls back to built-in defaults: `opencode/minimax-m2.5-free`, 50
steps, two repair attempts, a 30 minute timeout, and no deep dives. The config
path defaults to `~/.config/arc-agent/config.yaml`; set `ARC_AGENT_CONFIG` or
pass `--config <path>` to use another file. The CLI flag takes precedence over
the environment variable. Repair attempts use `repair_model` or `--repair-model`
when set, and otherwise reuse the generation model. Use `--quiet` as a clearer
alias for `--agent-output=false`; explicit `--agent-output` wins if both are
supplied. Set `agent_command` in that config, or
`ARC_AGENT_COMMAND`, to override the OpenCode executable used by `agent doctor`,
`agent run`, and workflow generation. `agent run` also honors `workdir` and
`timeout` config defaults, or `ARC_AGENT_WORKDIR` and `ARC_AGENT_TIMEOUT`;
command flags take precedence.

By default, `arc-agent new` writes only `DESIGN.md` and `diagram.mmd` after the
agent-generated stages complete. Set `new_render_excalidraw: true` in config, or
pass `--render-excalidraw`, to also write `diagram.excalidraw` and
`diagram.excalidraw.png`. The PNG export uses the existing `excalirender`
settings: `excalidraw_exporter`, `excalidraw_export_command`, and
`excalidraw_export_scale`.

`arc-agent new` defaults to `--agent-permissions restricted`: OpenCode can read
the generated workspace, edit only the current stage artifact, and cannot use
bash or web tools. `--agent-permissions workspace` allows reads and writes in
the generated workspace, asks before bash, and keeps web access denied.
`--agent-permissions full` allows broad read/write access, bash, external
directories, and web fetch/search for trusted runs. Fine-grained overrides can
be layered on top with `--agent-read-scope workspace|repo|all`,
`--agent-write-scope artifact|workspace|repo|all`,
`--agent-bash deny|ask|allow`, and `--agent-web deny|ask|allow`.

Successful generation runs print a final `summary:` block with the workspace
path, files written, stages run, retries, and validation errors that required
repair.

Use `--dry-run` to inspect the planned workspace, stages, dependencies, expected
artifact paths, generation model, repair model, step budget, retry policy, and
timeout without generating stage artifacts:

```bash
arc-agent new "Design a URL shortener like Bitly" --dry-run
arc-agent new "Design a URL shortener like Bitly" --dry-run --json
```

Use `--from-stage <name>` to resume from a generated stage after fixing a failed
workspace. Valid resume stages are `requirements`, `entities`, `api`,
`high-level-design`, `deep-dives`, and `diagram`.

```bash
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly --from-stage api
```

Plain reruns with an existing `arc.yaml` automatically resume from the first
pending, running, failed, or invalid generated stage and print that decision
before execution. Use `--restart` when you intentionally want to overwrite the
workflow state and run from requirements again.

## Inspect, Validate, and Render

Inspect a design workspace when you need the current resume point before
rerunning generation:

```bash
arc-agent inspect designs/bitly
arc-agent status designs/bitly --json
arc-agent inspect --no-mermaid designs/bitly
```

The report summarizes manifest stage state, validation failures, rendered output
presence, the inferred `--from-stage` resume point, and the next command to run.
`status` is an alias for `inspect`. Use `--json` for machine-readable status
without converting invalid workspaces into command failures.

Validate either a single YAML artifact or a complete design workspace without
starting an agent. `diagram.mmd` and `06-diagram.yaml` Mermaid blocks are parsed
with `mmdc` so syntax errors are caught before completion:

```bash
arc-agent validate designs/bitly
arc-agent validate designs/bitly/03-api.yaml
arc-agent validate designs/bitly/diagram.mmd
arc-agent validate --no-mermaid designs/bitly
arc-agent validate --json designs/bitly
```

Validation failures name the affected artifact, violated rule, and actionable
message. Mermaid validation is strict by default, including a missing `mmdc`
failure; `--no-mermaid` skips only the external Mermaid CLI parse while keeping
YAML schema and cross-artifact reference checks enabled. Rendering remains
strict and refuses invalid workspaces before writing deterministic outputs from
validated YAML. Use `--json` on `validate` for structured pass/fail results,
including invalid reports that still exit non-zero:

```bash
arc-agent render designs/bitly
arc-agent render designs/bitly --format markdown
arc-agent render designs/bitly --format mermaid
arc-agent render designs/bitly --format svg,png,excalidraw
arc-agent render designs/bitly --format excalidraw --excalidraw-theme dark
arc-agent render designs/bitly --json
```

`--format` defaults to `all`, which writes both `DESIGN.md` and `diagram.mmd`.
Optional formats write `diagram.svg`, `diagram.png`, and `diagram.excalidraw`.
SVG and PNG use `mmdc`. Excalidraw rendering also uses `mmdc` when available to
reuse Mermaid's SVG layout geometry for cleaner editable scenes, then falls back
to arc-agent's pure-Go `flowchart LR` converter if Mermaid SVG rendering is not
available. Set `render_formats` in config to change the default render outputs,
and set `excalidraw_theme` or `--excalidraw-theme` to choose `light` or `dark`.

For Excalidraw PNG/SVG exports, install
[`excalirender`](https://github.com/JonRC/excalirender) and request
`excalidraw-png` or `excalidraw-svg`. The exporter is optional; arc-agent only
requires it when those formats are enabled:

```bash
curl -fsSL https://raw.githubusercontent.com/JonRC/excalirender/main/install.sh | sh
arc-agent render designs/bitly --format excalidraw,excalidraw-png,excalidraw-svg
```

Use `--excalidraw-exporter none` or omit `excalidraw-png`/`excalidraw-svg` from
`render_formats` to disable image export. Use `--excalidraw-export-command` if
the `excalirender` binary is not on `PATH`, and `--excalidraw-export-scale` to
override the default `2x` export scale. Use `--json` on `render` for the
rendered output list.

## Benchmarking

Use the fixed system-design benchmark to compare existing outputs over time
without invoking a model:

```bash
make benchmark
arc-agent benchmark evaluate --root . --out benchmark/scorecard.json --no-mermaid
```

The command evaluates the two benchmark prompts documented in
[docs/internal/system-design-benchmark-runbook.md](docs/internal/system-design-benchmark-runbook.md).
It validates `arc-agent` workspaces under `designs/<prompt-slug>` with the
built-in validator, checks public-skill `diagram.mmd` files with `mmdc` when
`--no-mermaid` is not set, and writes a comparable JSON scorecard. Scores are
deterministic coverage and completeness metrics for regression tracking, not a
replacement for human design review.

## Troubleshooting

Use the low-level agent commands to verify OpenCode independently of the design
workflow:

```bash
arc-agent agent doctor
arc-agent agent run "Design a URL shortener like Bitly" --dry-run --max-steps 3
```

`agent doctor` also reports render dependency coverage. Built-in render formats
(`markdown`, `mermaid`, and editable `excalidraw`) are always listed. Optional
image formats report `mmdc` and `excalirender` availability, versions when the
tools expose them, supported formats, and install commands.

If a workflow stops after repair is exhausted, run `arc-agent validate` against
the workspace or failed artifact, fix the reported YAML issue, then resume with
`arc-agent new --from-stage <stage>`.

## Library Usage

```go
import "gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
```

The public package exposes deterministic artifact names, typed YAML contracts,
workspace validation, and rendering helpers. See
[docs/artifacts.md](docs/artifacts.md) for artifact schemas and
[docs/usage.md](docs/usage.md) for CLI workflows.

### AI Agent Skill

This project ships a [SKILL.md](.skills/default/SKILL.md) following the [Agent Skills open standard](https://agentskills.io). Install it so your coding agent knows all commands and options.

**Quick install with [`skills`](https://skills.sh) CLI** (by Vercel Labs):

```bash
npx skills add ariel-frischer/arc-agent
```

<details>
<summary><strong>Manual install</strong></summary>

**Claude Code** — Skills live in `~/.claude/skills/` (global) or `.claude/skills/` (project-local).

```bash
# Global — available in all projects
mkdir -p ~/.claude/skills/arc-agent
curl -fsSL https://gitlab.com/ariel-frischer/arc-agent/-/raw/main/.skills/default/SKILL.md \
  -o ~/.claude/skills/arc-agent/SKILL.md

# Project-local — checked into this repo only
mkdir -p .claude/skills/arc-agent
curl -fsSL https://gitlab.com/ariel-frischer/arc-agent/-/raw/main/.skills/default/SKILL.md \
  -o .claude/skills/arc-agent/SKILL.md
```

**Codex CLI** — reads skills from `~/.codex/skills/` (global) or `.codex/skills/` (project-local).

```bash
# Global
mkdir -p ~/.codex/skills/arc-agent
curl -fsSL https://gitlab.com/ariel-frischer/arc-agent/-/raw/main/.skills/default/SKILL.md \
  -o ~/.codex/skills/arc-agent/SKILL.md

# Project-local
mkdir -p .codex/skills/arc-agent
curl -fsSL https://gitlab.com/ariel-frischer/arc-agent/-/raw/main/.skills/default/SKILL.md \
  -o .codex/skills/arc-agent/SKILL.md
```

Or pass directly: `codex --instructions .skills/default/SKILL.md`

</details>

## Development

```bash
make build          # Build binary
make test           # Run tests
make lint           # Run linters
make format         # Format code
```

CI runs `make test`, `make lint`, `make build`, and a GoReleaser snapshot
dry-run on GitLab. Keep those Make targets as the source of truth for quality
gates. The pipeline does not install optional render tools such as `mmdc` or
`excalirender`; install them locally when validating Mermaid syntax or exporting
rendered diagram images end to end.

Developer-facing architecture notes live in
[docs/developer-guide.md](docs/developer-guide.md).

## More Docs

| Doc | Audience | Covers |
|---|---|---|
| [docs/usage.md](docs/usage.md) | CLI users | Install checks, generation, resume, validation, rendering, troubleshooting. |
| [docs/artifacts.md](docs/artifacts.md) | CLI users and library consumers | Workspace files, YAML contracts, validation rules, rendered outputs. |
| [docs/developer-guide.md](docs/developer-guide.md) | Contributors | Package boundaries, workflow execution, tests, extension points. |
| [docs/workflow-buildout.md](docs/workflow-buildout.md) | Contributors | Workflow roadmap and design notes. |

## Workflow Roadmap

See [docs/workflow-buildout.md](docs/workflow-buildout.md) for the planned
system design workflow, stages, schemas, prompts, validation loop, and relevant
agent skills.

## Shell Completion

```bash
# Bash
source <(arc-agent completion bash)

# Zsh
source <(arc-agent completion zsh)

# Fish
arc-agent completion fish > ~/.config/fish/completions/arc-agent.fish
```

## License
[MIT](LICENSE)
