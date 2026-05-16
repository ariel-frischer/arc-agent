---
name: polish
description: "Post-implementation polish for arc-agent: changelog, docs, tests, lint, format, install, and final verification."
---

# Polish

Run after completing a feature, bugfix, refactor, or release-prep change in
`arc-agent`.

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

For releases:

```bash
chlog release 0.1.0
chlog sync
```

### 2. Documentation

Check these files whenever behavior, commands, release flow, or architecture
changes:

| File | What to check |
|------|---------------|
| `README.md` | Usage, examples, flags, install instructions |
| `AGENTS.md` / `CLAUDE.md` | Commands, package layout, architecture notes |
| `docs/**/*.md` | User-facing and developer workflow details |
| `.agents/skills/**/SKILL.md` | Repo-local agent workflows |
| `.claude/skills/polish/SKILL.md` | Legacy repo-local polish workflow |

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

For release-prep changes, also run:

```bash
chlog check
goreleaser check
goreleaser release --snapshot --clean --skip=publish
```

### 4. Install

If CLI behavior changed, install the updated binary:

```bash
make go-install
```

### 5. Final Check

Confirm the worktree status and report any uncommitted files intentionally left
behind:

```bash
git status --short
```
