<div align="center">

<pre align="center">
▄▀█ █▀▄ █▀▀   ▄▀█ █▀▀ █▀▀ █▄ █ ▀█▀
█▀█ █▀▄ █▄▄   █▀█ █▄█ ██▄ █ ▀█  █&nbsp;
</pre>

**Validated System Design Workspaces**

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
![Platform: macOS + Linux](https://img.shields.io/badge/platform-macOS%20%7C%20Linux-blue)

`arc-agent` is a Go CLI and library for generating architecture artifacts from system design prompts. It runs each design stage through a non-interactive agent session or direct structured-output runner, validates the output, repairs failures, and renders reviewable Markdown and Mermaid diagrams.

</div>

## Install

> **macOS and Linux only.** Windows users should run the installer from WSL.

```bash
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/install.sh | sh
```

## Prerequisites

Core install gives you the `arc-agent` binary. Add only the tools for the path you use:

- Agent runner: [OpenCode](https://github.com/sst/opencode), [Codex](https://github.com/openai/codex), or [Claude Code CLI](https://github.com/anthropics/claude-code).
- Direct runner: [OpenCode Go](https://dev.opencode.ai/docs/go/) API key.
- Mermaid validation or SVG/PNG render: [`mmdc`](https://github.com/mermaid-js/mermaid-cli).
- Excalidraw PNG/SVG export: [`excalirender`](https://github.com/JonRC/excalirender).

See [Usage Guide: Prerequisites](docs/usage.md#prerequisites) for install commands, checks, and per-tool use cases.

Run first-time setup to choose a recommended runner, configure the fallback agent, save an OpenCode Go key for direct mode when selected, and check local dependencies:

```bash
arc-agent init
```

`arc-agent init` uses keyboard selectors in interactive terminals. Automation can skip prompts with flags, for example:

```bash
arc-agent init --runner direct --agent opencode --model opencode-go/kimi-k2.6 --opencode-go-api-key "$OPENCODE_GO_API_KEY"
```

## Quickstart

**1. Install the skill** so your coding agent knows how to use arc-agent:

```bash
npx skills add ariel-frischer/arc-agent
```

**2. Ask your agent** for a design workspace:

> "Use the arc-agent skill to design a URL shortener like Bitly under designs/bitly"

Your agent will choose the runner, validate the workspace, and render the reviewable outputs.

**Or run it directly:**

```bash
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly
arc-agent inspect designs/bitly
arc-agent validate designs/bitly
arc-agent render designs/bitly --format all
```

Generated workspaces contain `arc.yaml`, staged YAML artifacts, `diagram.mmd`, and `DESIGN.md`.

## Features

- **Staged design workflow** — Requirements, entities, API, high-level design, optional deep dives, and diagrams run as separate focused stages.
- **Structured YAML artifacts** — Stage outputs can be validated, diffed, rendered, benchmarked, and consumed by other tools.
- **Deterministic validation** — The CLI checks schemas, cross-artifact references, manifest state, and Mermaid syntax instead of trusting agent self-reports.
- **Repair and resume** — Invalid stages get concrete validation errors and retry attempts; interrupted workspaces resume from the first pending or invalid stage.
- **Multiple runners** — Use OpenCode, Codex, Claude Code, or direct OpenCode Go structured-output mode.
- **Rendered outputs** — Generate `DESIGN.md`, `diagram.mmd`, optional SVG/PNG images, editable Excalidraw files, and Excalidraw image exports.
- **Scoped agent permissions** — Restrict provider reads, writes, bash, web access, and context discovery around generated workspaces.
- **Benchmarking** — Evaluate fixed system-design outputs into a repeatable scorecard.
- **Go library** — Import deterministic artifact, validation, rendering, and inspection helpers from `pkg/arcagent`.
- **AI Agent Skill** — `.skills/default/SKILL.md` documents commands, runner choices, artifact expectations, and validation flow.

## Usage

```bash
arc-agent new "prompt" [flags]
  --out <dir>                    Workspace directory; default is designs/<slug>
  --runner auto|agent|direct     Workflow runner; default auto
  --direct                       Shorthand for --runner direct
  --agentic                      Shorthand for --runner agent
  --agent opencode|codex|claude  Provider for agent runner; default opencode
  --model <model>                Generation model
  --repair-model <model>         Repair model; defaults to generation model
  --max-steps <n>                Prompt-level step budget per generated stage
  --max-retries <n>              Repair attempts after validation failure
  --deep-dives                   Include 05-deep-dives.yaml
  --render-excalidraw            Render diagram.excalidraw and image output after generation
  --from-stage <stage>           Resume from requirements|entities|api|high-level-design|deep-dives|diagram
  --restart                      Regenerate from requirements
  --dry-run                      Print the plan without creating generated artifacts
  --json                         Emit machine-readable output where supported

arc-agent inspect <workspace>    Summarize manifest state, validation failures, rendered outputs, and next action
arc-agent status <workspace>     Alias for inspect
arc-agent validate <path>        Validate a workspace, YAML artifact, or diagram.mmd
arc-agent render <workspace>     Render deterministic outputs from validated YAML
arc-agent benchmark evaluate     Evaluate fixed benchmark outputs into a scorecard
arc-agent init                   Initialize user config and run setup checks
arc-agent agent doctor           Check provider and render dependency availability
arc-agent agent run "prompt"     Run one low-level non-interactive provider session
arc-agent version                Show version info
arc-agent completion <shell>     Shell completion: bash|zsh|fish|powershell
```

By default, `arc-agent new` uses `--runner auto`. Auto selects the direct OpenCode Go structured-output runner when an API key is available and the effective model supports strict `response_format: json_schema` output. With no configured model, auto uses direct model `opencode-go/kimi-k2.6`. If no key is available, or the selected model is not supported by direct mode, auto falls back to the agent runner.

The agent runner uses OpenCode in non-interactive run mode unless configured otherwise:

```bash
opencode run --dir <workspace> -m opencode/minimax-m2.5-free "<prompt>"
```

Codex uses `codex exec --json`. Claude Code uses `claude -p --output-format stream-json --verbose`. Agent workflows default to full bash/web permissions inside an isolated temp copy of the selected `--out` workspace, so provider context is limited to the generated design directory before the current stage artifact is copied back.

### Agent sandbox defaults

With the default `agent_context_scope: workspace`, every agent runs against a temporary copy of `--out`; only the expected stage artifact is copied back.

| Agent | Sandbox behavior |
|---|---|
| OpenCode | Uses `--dir <isolated-out>` plus per-run `OPENCODE_CONFIG_CONTENT` that denies external directories and scopes file tools to the workspace. |
| Codex | Uses `-C <isolated-out> --sandbox workspace-write --skip-git-repo-check --ephemeral` with non-interactive approval config and sandbox network enabled when web is allowed. |
| Claude Code | Uses `--permission-mode bypassPermissions`, per-run sandbox `--settings`, `--setting-sources project,local`, strict empty MCP config, disabled slash commands, a small built-in tool list, and `--no-session-persistence` inside the isolated workspace. Claude sandboxing requires macOS Seatbelt or Linux/WSL2 `bubblewrap` + `socat`. |

Use `--agent-context-scope cwd` only when the provider should see the caller repository. The isolated workspace includes a workspace-local `arc-agent` helper on `PATH` so agents can validate artifacts without reading the caller repo. See [Agent Sandboxing](docs/agent-sandboxing.md) for details.

Direct mode bypasses provider CLI sessions and calls OpenCode Go's structured-output API:

```bash
arc-agent config set opencode_go_api_key ...
arc-agent new "Design a URL shortener like Bitly" --direct
```

Direct mode writes canonical YAML from strict JSON schema responses, then uses the same validation, repair, resume, and render flow. See [Direct Mode](docs/direct-mode.md) for supported OpenCode Go models and notes on Codex/Claude structured-output alternatives.

## Configuration

User-level defaults live at `~/.config/arc-agent/config.yaml`. Override the config path with `ARC_AGENT_CONFIG` or `--config`.

Use `arc-agent config set <key> <value>`, `arc-agent config get <key>`, `arc-agent config toggle <bool-key>`, and `arc-agent config keys` for common user-level settings. `opencode_go_api_key` is stored separately in `~/.config/arc-agent/secrets.yaml`.

```yaml
runner: auto
agent: opencode
agent_command: opencode
model: opencode-go/kimi-k2.6
repair_model:
max_steps: 50
max_retries: 2
timeout: 30m
deep_dives: false
output_dir: designs
agent_output: true
agent_permissions: full
agent_read_scope: all
agent_write_scope: all
agent_context_scope: workspace
agent_bash: allow
agent_web: allow
render_formats:
  - markdown
  - mermaid
excalidraw_theme: dark
new_render_excalidraw: false
```

CLI flags override config and environment values. Common environment overrides include `ARC_AGENT_AGENT`, `ARC_AGENT_COMMAND`, `ARC_AGENT_WORKDIR`, `ARC_AGENT_TIMEOUT`, `ARC_AGENT_PERMISSIONS`, `ARC_AGENT_READ_SCOPE`, `ARC_AGENT_WRITE_SCOPE`, `ARC_AGENT_CONTEXT_SCOPE`, `ARC_AGENT_BASH`, and `ARC_AGENT_WEB`.

Direct mode reads the API key from saved config, `OPENCODE_GO_API_KEY`, `OPENCODE_ZEN_API_KEY`, `OPENCODE_API_KEY`, or `.env`. If no key is found during a direct run, arc-agent prompts once and saves the pasted key to `secrets.yaml`.

## Examples

Browse tracked generated workspaces in [examples/](examples/). Each example
includes the validated YAML artifacts, `DESIGN.md`, Mermaid source and PNG/SVG
renders, and dark-theme Excalidraw source plus PNG/SVG renders.

```bash
# Default auto workflow: direct with an OpenCode Go key, otherwise agentic OpenCode
arc-agent new "Design a URL shortener like Bitly"

# Explicit output directory
arc-agent new "Design a notification system" --out designs/notifications

# Codex-backed dry run
arc-agent new "Design a file storage service" --agent codex --dry-run

# Explicit schema-first direct runner
arc-agent new "Design a chat system" --direct

# Explicit agentic provider runner
arc-agent new "Design a chat system" --agentic --agent codex

# Include deep-dive artifacts and Excalidraw output
arc-agent new "Design a video platform" --deep-dives --render-excalidraw

# Inspect, validate, and render an existing workspace
arc-agent inspect designs/bitly
arc-agent validate designs/bitly
arc-agent render designs/bitly --format markdown,mermaid,excalidraw
```

## Workspace Structure

```text
designs/bitly/
  arc.yaml
  01-requirements.yaml
  02-entities.yaml
  03-api.yaml
  04-high-level-design.yaml
  05-deep-dives.yaml          # only when --deep-dives is used
  06-diagram.yaml
  diagram.mmd
  diagram.svg                 # optional
  diagram.png                 # optional
  diagram.excalidraw          # optional
  diagram.excalidraw.png      # optional
  diagram.excalidraw.svg      # optional
  DESIGN.md
```

Rendering formats:

| Format | Output |
|---|---|
| `markdown` | `DESIGN.md` |
| `mermaid` | `diagram.mmd` |
| `svg` | `diagram.svg` rendered with `mmdc` from mermaid-js/mermaid-cli |
| `png` | `diagram.png` rendered with `mmdc` from mermaid-js/mermaid-cli |
| `excalidraw` | `diagram.excalidraw` |
| `excalidraw-png` | `diagram.excalidraw.png` exported with `excalirender` |
| `excalidraw-svg` | `diagram.excalidraw.svg` exported with `excalirender` |
| `all` | `markdown` and `mermaid` |

## AI Agent Skill

arc-agent ships a [SKILL.md](.skills/default/SKILL.md) following the [Agent Skills open standard](https://agentskills.io). Install it so your coding agent knows all commands and options.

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

## Alternate Installation Methods

**Go install**:

```bash
go install gitlab.com/ariel-frischer/arc-agent/cmd/arc-agent@latest
```

**Library only**:

```bash
go get gitlab.com/ariel-frischer/arc-agent
```

```go
import "gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
```

**From source**:

```bash
git clone https://gitlab.com/ariel-frischer/arc-agent.git
cd arc-agent
make bin             # Binary at bin/arc-agent
make install-global  # Install globally to GOPATH/bin
```

## Development

```bash
make build          # Build binary
make test           # Run tests
make lint           # Run linters
make format         # Format code
make benchmark      # Evaluate fixed benchmark outputs
```

CI runs `make test`, `make lint`, `make build`, and a GoReleaser snapshot dry run on GitHub Actions. The pipeline does not install optional render tools such as `mmdc` or `excalirender`; install them locally when validating Mermaid syntax or exporting rendered diagram images end to end.

## More Docs

| Doc | Audience | Covers |
|---|---|---|
| [docs/usage.md](docs/usage.md) | CLI users | Install checks, generation, resume, validation, rendering, troubleshooting. |
| [docs/artifacts.md](docs/artifacts.md) | CLI users and library consumers | Workspace files, YAML contracts, validation rules, rendered outputs. |
| [docs/direct-mode.md](docs/direct-mode.md) | CLI users and contributors | OpenCode Go direct runner behavior, supported models, auth, and Codex/Claude structured-output research. |
| [docs/agent-sandboxing.md](docs/agent-sandboxing.md) | CLI users and contributors | Provider sandbox behavior, permission profiles, context scope, and temp workspace rationale. |
| [docs/system-design-command-cookbook.md](docs/system-design-command-cookbook.md) | CLI users and evaluators | Ready-to-run system design prompts for common architecture exercises. |
| [docs/developer-guide.md](docs/developer-guide.md) | Contributors | Package boundaries, workflow execution, tests, extension points. |
| [docs/internal/system-design-benchmark-runbook.md](docs/internal/system-design-benchmark-runbook.md) | Maintainers | Benchmark prompts, run workflow, and scoring notes. |
| [docs/internal/system-design-benchmark-comparison.md](docs/internal/system-design-benchmark-comparison.md) | Maintainers | Benchmark rubric, model/workflow rankings, score matrix, and findings. |
| [docs/internal/system-design-skills-comparison.md](docs/internal/system-design-skills-comparison.md) | Maintainers | Reference skill shortlist, near misses, and takeaways for arc-agent prompt strategy. |
| [docs/internal/agentic-stage-flexibility-evaluation.md](docs/internal/agentic-stage-flexibility-evaluation.md) | Maintainers | Stage flexibility evaluation notes, run summary, and cross-artifact editing observations. |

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
