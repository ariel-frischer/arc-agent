# Agent Skill Installation

arc-agent ships a [SKILL.md](../.skills/default/SKILL.md) following the
[Agent Skills open standard](https://agentskills.io). The fastest install path
is the [`skills`](https://skills.sh) CLI:

```bash
npx skills add ariel-frischer/arc-agent
```

## Claude Code

Claude Code skills live in `~/.claude/skills/` for global installs or
`.claude/skills/` for project-local installs.

```bash
# Global - available in all projects
mkdir -p ~/.claude/skills/arc-agent
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/.skills/default/SKILL.md \
  -o ~/.claude/skills/arc-agent/SKILL.md

# Project-local - checked into this repo only
mkdir -p .claude/skills/arc-agent
curl -fsSL https://raw.githubusercontent.com/ariel-frischer/arc-agent/main/.skills/default/SKILL.md \
  -o .claude/skills/arc-agent/SKILL.md
```

Then use `/arc-agent` in conversations.

## OpenCode

OpenCode reads skills from `~/.claude/skills/` for global installs or
`.opencode/skills/` for project-local installs.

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

## Codex CLI

Codex CLI reads skills from `~/.codex/skills/` for global installs or
`.codex/skills/` for project-local installs.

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

Or pass the skill directly:

```bash
codex --instructions .skills/default/SKILL.md
```
