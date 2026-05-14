<div align="center">

**arc-agent**

Agentic system design CLI that generates validated architecture docs and Mermaid diagrams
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
make build    # Binary at bin/arc-agent
```

## Usage

```bash
arc-agent --help
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly
arc-agent new "Design a URL shortener like Bitly" --dry-run
arc-agent validate designs/bitly
arc-agent agent doctor
arc-agent agent run "Design a URL shortener like Bitly"
```

By default, `arc-agent` uses OpenCode in non-interactive run mode:

```bash
opencode run -q -m opencode/minimax-m2.5-free "<prompt>"
```

Each run injects a prompt-level step budget. The current default is 8 steps.

The workflow command creates an explicit `arc.yaml` manifest, runs each design
stage as a separate non-interactive OpenCode session, validates the generated
YAML artifact before continuing, and retries invalid stage output once by
default. Use `--from-stage <name>` to resume from a named stage, or `--dry-run`
to inspect the planned stages, artifact paths, dependencies, model, step budget,
and retry policy without generating stage artifacts.

## Library Usage

```go
import "gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
```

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
