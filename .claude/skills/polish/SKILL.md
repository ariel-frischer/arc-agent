---
name: polish
description: Post-implementation polish for arc-agent: changelog, docs, tests, lint, format, install, and final verification.
---

# Polish

Run after completing a feature, bugfix, or refactor in `arc-agent`.

## Steps

### 1. Changelog

Use `chlog` for non-trivial changes:

```bash
chlog add added "Description of new feature"
chlog add fixed "Description of bug fix"
chlog add changed "Description of change"
chlog sync
chlog check
```

Skip changelog entries only for trivial scaffolding or documentation-only cleanup.

### 2. Documentation

Check these files whenever behavior, commands, or architecture changes:

| File | What to check |
|------|---------------|
| `README.md` | Usage, examples, flags, install instructions |
| `AGENTS.md` / `CLAUDE.md` | Commands, package layout, architecture notes |
| `.skills/default/SKILL.md` | Agent-facing command reference |
| `.claude/skills/polish/SKILL.md` | Repo-specific polish workflow |

### 3. Verification

Run these in order:

```bash
make test
make lint
make format
make build
go build ./...
go vet ./...
go test ./...
```

### 4. Install

If the CLI behavior changed, install the updated binary:

```bash
make go-install
```

### 5. Final Check

Confirm the worktree status and report any uncommitted files intentionally left behind:

```bash
git status --short
```
