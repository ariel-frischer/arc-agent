<div align="center">

<pre align="center">
▄▀█ █▀▄ █▀▀   ▄▀█ █▀▀ █▀▀ █▄ █ ▀█▀
█▀█ █▀▄ █▄▄   █▀█ █▄█ ██▄ █ ▀█  █ 
</pre>

Validated system design workspaces from agentic workflows.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

</div>

`arc-agent` is a Go CLI and library for generating architecture artifacts from system design prompts. It runs each design stage through either a non-interactive agent session or the direct structured-output runner, validates the structured output, repairs failures, and renders reviewable Markdown and Mermaid diagrams.

## Why arc-agent?

- **Focused stages beat one giant chat**: requirements, entities, API, high-level design, deep dives, and diagrams run as separate sessions with targeted prompts and smaller context.
- **YAML output is structured and programmatic**: stage artifacts can be validated, diffed, rendered, benchmarked, and consumed by other tools.
- **Validation owns quality**: the CLI checks schemas, cross-artifact references, and Mermaid syntax instead of trusting the agent to self-report success.
- **Repair and resume are built in**: invalid stages get concrete validation errors and retry attempts; interrupted workspaces resume from the first pending or invalid stage.
- **Output is reproducible**: `DESIGN.md`, `diagram.mmd`, optional image outputs, and benchmark scorecards are generated from validated files.
- **It complements skills**: a Skill.md can guide a single session, but it cannot reliably own state, clear context between stages, validate files, or orchestrate repair loops. Use skills for quick brainstorming; use `arc-agent` when the design needs to be reviewable and repeatable.

## Install

> **macOS and Linux only.** Windows users should run the installer from WSL.

```bash
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/install.sh | sh
```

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

## Quick Start

```bash
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly
arc-agent inspect designs/bitly
arc-agent validate designs/bitly
arc-agent render designs/bitly --format all
```

Generated workspaces contain `arc.yaml`, staged YAML artifacts, `diagram.mmd`, and `DESIGN.md`.

By default, `arc-agent` uses OpenCode in non-interactive run mode:

```bash
opencode run --dir <workspace> -m opencode/minimax-m2.5-free "<prompt>"
```

The provider can be changed with `--agent opencode|codex|claude` or config `agent: opencode|codex|claude`. Codex uses `codex exec --json` by default and arc-agent summarizes the JSONL stream into compact status output. Set `codex_output.mode: full` to keep Codex's native transcript. Claude Code uses `claude -p --output-format stream-json --verbose` and formats that stream with the same `cclean`-style defaults used by autospec. Set `cclean.style: raw` to keep Claude's raw JSONL transcript. For now, `arc-agent new --agent claude` defaults to full agent permissions so Claude can write artifacts non-interactively. Set `agent_command` in config or `ARC_AGENT_COMMAND` to run a compatible wrapper instead of the provider default.

For schema-first generation without a provider CLI session, use the direct OpenCode Go runner:

```bash
OPENCODE_GO_API_KEY=... arc-agent new "Design a URL shortener like Bitly" --direct
arc-agent new "Design a URL shortener like Bitly" --runner direct --model kimi-k2.6
```

Direct mode calls OpenCode Go's chat-completions API with JSON schema response format, converts the validated JSON into canonical YAML artifacts, then uses the same local validation, repair, resume, and render pipeline. The default direct model is `kimi-k2.6`. The API key is read from `OPENCODE_GO_API_KEY`, `OPENCODE_ZEN_API_KEY`, `OPENCODE_API_KEY`, `.env`, or `~/.config/arc-agent/secrets.yaml`. If no key is found during a direct run, `arc-agent` prompts once, saves the pasted key as `opencode_go_api_key` in `secrets.yaml`, and reports the saved path.

## Design Workflow

`arc-agent new` creates an explicit `arc.yaml` manifest, then runs each design stage through the selected runner. Each stage prompt includes a shared Hello Interview rubric, prompt operating rules for source hierarchy and validation priority, and deterministic reference cards selected from the user prompt, such as scaling reads, large blobs, contention, realtime updates, search, or long-running tasks. The references are injected by `arc-agent`; stage agents do not need to search external docs or invoke skills while running.

Each generated YAML artifact is validated by the CLI before the next stage starts, and each stage prompt instructs the agent to run `arc-agent validate <artifact>` before claiming completion. Diagram validation also parses Mermaid with `mmdc`. Invalid stage output gets two repair attempts by default, using the validation errors as repair context.

```bash
arc-agent new "Design a URL shortener like Bitly"
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly
arc-agent new "Design a URL shortener like Bitly" --model fast-model --repair-model strong-model
arc-agent new "Design a URL shortener like Bitly" --direct
arc-agent new "Design a URL shortener like Bitly" --agent codex --dry-run
arc-agent new "Design a URL shortener like Bitly" --deep-dives
arc-agent new "Design a URL shortener like Bitly" --render-excalidraw
arc-agent new "Design a URL shortener like Bitly" --from-stage api
```

If `--out` is omitted, the workspace is created at `designs/<slug>` derived from the prompt. Defaults are the `agent` runner, `opencode`, `opencode/minimax-m2.5-free`, 50 steps, two repair attempts, a 30 minute timeout, restricted agent permissions, workspace-only project context, and no deep dives. The temporary exception is `--agent claude`, which defaults to full permissions unless `--agent-permissions` or config `agent_permissions` is set. Plain reruns with an existing `arc.yaml` resume from the first pending, running, failed, or invalid generated stage. Use `--restart` to start over.

See [docs/usage.md](docs/usage.md) for the full flag and config reference.

## Inspect, Validate, and Render

```bash
arc-agent inspect designs/bitly
arc-agent status designs/bitly --json
arc-agent inspect --no-mermaid designs/bitly
```

`inspect` reports manifest state, validation failures, rendered outputs, the inferred resume point, and the next command to run. `status` is an alias.

Validate one YAML artifact or a complete workspace without starting an agent:

```bash
arc-agent validate designs/bitly
arc-agent validate designs/bitly/03-api.yaml
arc-agent validate designs/bitly/diagram.mmd
arc-agent validate --no-mermaid designs/bitly
arc-agent validate --json designs/bitly
```

Validation failures name the affected artifact, violated rule, and actionable message. Mermaid validation is strict by default; `--no-mermaid` skips only the external Mermaid CLI parse.

Render deterministic outputs from validated YAML:

```bash
arc-agent render designs/bitly
arc-agent render designs/bitly --format markdown
arc-agent render designs/bitly --format mermaid
arc-agent render designs/bitly --format svg,png,excalidraw
arc-agent render designs/bitly --format excalidraw --excalidraw-theme dark
arc-agent render designs/bitly --json
```

`--format all` writes `DESIGN.md` and `diagram.mmd`. Optional formats include `svg`, `png`, `excalidraw`, `excalidraw-png`, and `excalidraw-svg`; image export uses `mmdc` and, for Excalidraw exports, optional [`excalirender`](https://github.com/JonRC/excalirender).

## Benchmarking

Use the fixed system-design benchmark to compare existing outputs over time without invoking a model:

```bash
make benchmark
arc-agent benchmark evaluate --root . --out benchmark/scorecard.json --no-mermaid
```

The command evaluates the two benchmark prompts documented in [docs/internal/system-design-benchmark-runbook.md](docs/internal/system-design-benchmark-runbook.md). It validates `arc-agent` workspaces under `designs/<prompt-slug>` with the built-in validator, checks public-skill `diagram.mmd` files with `mmdc` when `--no-mermaid` is not set, and writes a comparable JSON scorecard. Scores are deterministic coverage and completeness metrics for regression tracking, not a replacement for human design review.

## Troubleshooting

Use the low-level agent commands to verify the selected provider independently of the design workflow:

```bash
arc-agent agent doctor
arc-agent agent run "Design a URL shortener like Bitly" --dry-run --max-steps 3
arc-agent agent run "Design a URL shortener like Bitly" --dry-run --agent claude
```

`agent doctor` also reports render dependency coverage. Built-in render formats (`markdown`, `mermaid`, and editable `excalidraw`) are always listed. Optional image formats report `mmdc` and `excalirender` availability, versions when the tools expose them, supported formats, and install commands.

If a workflow stops after repair is exhausted, run `arc-agent validate` against the workspace or failed artifact, fix the reported YAML issue, then resume with `arc-agent new --from-stage <stage>`.

## Library Usage

```go
import "gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
```

The public package exposes deterministic artifact names, typed YAML contracts, workspace validation, and rendering helpers. See [docs/artifacts.md](docs/artifacts.md) for artifact schemas and [docs/usage.md](docs/usage.md) for CLI workflows.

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
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/.skills/default/SKILL.md \
  -o ~/.claude/skills/arc-agent/SKILL.md

# Project-local — checked into this repo only
mkdir -p .claude/skills/arc-agent
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/.skills/default/SKILL.md \
  -o .claude/skills/arc-agent/SKILL.md
```

Then use `/arc-agent` in conversations.

**OpenCode** — reads skills from `~/.claude/skills/` (global) or `.opencode/skills/` (project-local).

```bash
# Global
mkdir -p ~/.claude/skills/arc-agent
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/.skills/default/SKILL.md \
  -o ~/.claude/skills/arc-agent/SKILL.md

# Project-local
mkdir -p .opencode/skills/arc-agent
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/.skills/default/SKILL.md \
  -o .opencode/skills/arc-agent/SKILL.md
```

**Codex CLI** — reads skills from `~/.codex/skills/` (global) or `.codex/skills/` (project-local).

```bash
# Global
mkdir -p ~/.codex/skills/arc-agent
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/.skills/default/SKILL.md \
  -o ~/.codex/skills/arc-agent/SKILL.md

# Project-local
mkdir -p .codex/skills/arc-agent
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/.skills/default/SKILL.md \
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

CI runs `make test`, `make lint`, `make build`, and a GoReleaser snapshot dry-run on GitLab. Keep those Make targets as the source of truth for quality gates. The pipeline does not install optional render tools such as `mmdc` or `excalirender`; install them locally when validating Mermaid syntax or exporting rendered diagram images end to end.

Developer-facing architecture notes live in [docs/developer-guide.md](docs/developer-guide.md).

## More Docs

| Doc | Audience | Covers |
|---|---|---|
| [docs/usage.md](docs/usage.md) | CLI users | Install checks, generation, resume, validation, rendering, troubleshooting. |
| [docs/artifacts.md](docs/artifacts.md) | CLI users and library consumers | Workspace files, YAML contracts, validation rules, rendered outputs. |
| [docs/developer-guide.md](docs/developer-guide.md) | Contributors | Package boundaries, workflow execution, tests, extension points. |
| [docs/workflow-buildout.md](docs/workflow-buildout.md) | Contributors | Workflow roadmap and design notes. |

## Workflow Roadmap

See [docs/workflow-buildout.md](docs/workflow-buildout.md) for the planned system design workflow, stages, schemas, prompts, validation loop, and relevant agent skills.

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
