# AGENTS.md

## Project

`arc-agent` is a Go CLI and library for generating validated system design
artifacts and Mermaid diagrams from an agentic workflow.

- Module: `gitlab.com/ariel-frischer/arc-agent`
- Binary: `arc-agent`
- Primary CLI framework: Cobra
- Agent runtime: OpenCode in non-interactive `run` mode

## Common Commands

```bash
make build             # Build ./bin/arc-agent with ldflags version metadata
make bin               # Alias for build
make install-global    # Install to GOPATH/bin
make test              # go test ./...
make test-v            # go test -v ./...
make test-coverage     # go test -race -coverprofile=coverage.out ./...
make lint              # golangci-lint run, or go vet ./... fallback
make format            # go fmt ./...
make run               # go run ./cmd/arc-agent/
make benchmark         # evaluate fixed benchmark outputs into benchmark/scorecard.json
```

Useful local CLI checks:

```bash
./bin/arc-agent --help
./bin/arc-agent new "Design a URL shortener like Bitly" --dry-run
./bin/arc-agent validate designs/bitly
./bin/arc-agent render designs/bitly --format all
./bin/arc-agent agent doctor
./bin/arc-agent agent run "Design a URL shortener like Bitly" --dry-run --max-steps 3
```

Mermaid validation depends on `mmdc` from `@mermaid-js/mermaid-cli`. If it is
missing, keep failures explicit and actionable; do not silently skip diagram
syntax validation unless the code path is intentionally designed to degrade.

## Repository Map

```text
cmd/arc-agent/              Cobra command layer and binary entry point
  main.go                   Thin executable entry point
  root.go                   Root command and shared flags
  new.go                    Workflow generation command
  validate.go               Validation command
  render.go                 Render command
  agent.go                  Low-level OpenCode runtime commands
  config.go                 Config command and helpers
  help.go                   Custom help formatting
  version.go                Version subcommand

internal/agent/             OpenCode non-interactive runner
internal/config/            ARC_AGENT config loading and defaults
internal/version/           ldflags-injected version metadata
internal/workflow/          Stage orchestration, prompts, repair, manifest logic
internal/workflow/prompts/  Stage prompt templates

pkg/arcagent/               Public library: artifacts, validation, rendering
pkg/arcagent/testdata/      Fixture workspaces and invalid cases

docs/                       Usage, artifact, runner, and developer docs
designs/                    Generated or sample design workspaces
scripts/                    Release and maintenance scripts
assets/                     Demo media
```

## Workflow Model

`arc-agent new` creates a design workspace, writes `arc.yaml`, then runs stage
prompts independently through OpenCode. Each stage writes one expected artifact,
validates it, and the CLI validates it again before continuing.

Expected stage outputs:

```text
arc.yaml
01-requirements.yaml
02-entities.yaml
03-api.yaml
04-high-level-design.yaml
05-deep-dives.yaml
06-diagram.yaml
diagram.mmd
DESIGN.md
```

Keep validation deterministic and agent-free. Agent output is untrusted until
the CLI validates YAML syntax, schema rules, cross-stage references, and Mermaid
syntax where applicable.

## Design Boundaries

- Keep Cobra command files thin: parse flags, call library or internal workflow
  code, and format command-level errors.
- Put reusable validation, rendering, and artifact behavior in `pkg/arcagent`.
- Keep OpenCode-specific process execution inside `internal/agent`.
- Keep multi-stage orchestration, prompt assembly, retry, and repair behavior in
  `internal/workflow`.
- Keep config loading and defaults in `internal/config`; environment variables
  use the `ARC_AGENT` prefix.
- Prefer dependency injection for process runners and filesystem boundaries in
  tests; avoid global mutable state.

## Coding Standards

- Prefer small, focused functions. Use guard clauses to keep control flow flat.
- Wrap errors with context, for example `fmt.Errorf("validating workspace: %w", err)`.
- Accept interfaces at boundaries, return concrete types from constructors and
  helpers unless an interface is required by callers.
- Use map-based table tests: `map[string]struct{ ... }`.
- Keep generated output deterministic so tests can compare exact files.
- Do not broaden public API surface in `pkg/arcagent` without a clear library use
  case.

## Testing Guidance

- Add or update tests next to changed behavior.
- For CLI behavior, prefer command-level tests under `cmd/arc-agent`.
- For validation and rendering behavior, use fixtures under
  `pkg/arcagent/testdata`.
- For workflow orchestration, keep tests focused on stage order, retry behavior,
  artifact paths, and validation handoff.
- When fixing a regression, add the smallest fixture that would have caught it.

## File Conventions

- Prompt templates live in `internal/workflow/prompts/`.
- Go templates use `[% %]` delimiters to avoid conflicts with GoReleaser-style
  `{{ }}` placeholders.
- Shell scripts in `scripts/` should stay executable.
- Generated design workspaces belong under `designs/<slug>/`.
- Release metadata is managed through `CHANGELOG.yaml`, `CHANGELOG.md`, and
  release scripts.

## Agent Workflow

- Check existing docs before changing behavior: `README.md`, relevant
  `docs/**/*.md` files, and relevant tests.
- Do not use `git stash`, `git reset --hard`, broad checkout, or broad staging.
- Multiple agents often work in this repository at the same time. Treat
  unrelated local changes as another agent's work. Do not rebase, stash, reset,
  checkout, or otherwise rewrite around those changes.
- Stage files explicitly if asked to commit.
- Create or update a dedicated bead for standalone or substantial units of work.
  Do not create beads for small in-session followups such as one-line doc
  corrections, wording tweaks, formatting fixes, or direct adjustments to work
  already underway. Use the `beads` skill for bd command details when a bead
  is warranted, and keep that bead updated through claim, progress, and close.
- For substantial implementation work, add acceptance criteria and relevant
  context as bead comments before editing code.
- After any feature, bugfix, refactor, or code change, run the project-local
  polish flow before handing the repo back. Use the `chlog` skill for
  `CHANGELOG.yaml`/`CHANGELOG.md` updates as part of polish, update relevant
  docs, then run focused tests plus `make format`, `make test`, and `make lint`
  when the required tools are available.

<!-- BEGIN BEADS INTEGRATION -->
## Issue Tracking with bd (beads)

**IMPORTANT**: This project uses **bd (beads)** for substantive issue tracking. Do NOT use markdown TODOs, task lists, or other tracking methods.

### Why bd?

- Dependency-aware: Track blockers and relationships between issues
- Git-friendly: Dolt-powered version control with native sync
- Agent-optimized: JSON output, ready work detection, discovered-from links
- Prevents duplicate tracking systems and confusion

### Quick Start

**Check for ready work:**

```bash
bd ready --json
```

**Create new issues:**

```bash
bd create "Issue title" --description="Detailed context" -t bug|feature|task -p 0-4 --json
bd create "Issue title" --description="What this issue is about" -p 1 --deps discovered-from:bd-123 --json
```

**Claim and update:**

```bash
bd update <id> --claim --json
bd update bd-42 --priority 1 --json
```

**Complete work:**

```bash
bd close bd-42 --reason "Completed" --json
```

### Issue Types

- `bug` - Something broken
- `feature` - New functionality
- `task` - Work item (tests, docs, refactoring)
- `epic` - Large feature with subtasks
- `chore` - Maintenance (dependencies, tooling)

### Priorities

- `0` - Critical (security, data loss, broken builds)
- `1` - High (major features, important bugs)
- `2` - Medium (default, nice-to-have)
- `3` - Low (polish, optimization)
- `4` - Backlog (future ideas)

### Workflow for AI Agents

1. **Check ready work**: `bd ready` shows unblocked issues
2. **Claim your task atomically**: `bd update <id> --claim`
3. **Work on it**: Implement, test, document
4. **Discover new work?** Create linked issue:
   - `bd create "Found bug" --description="Details about what was found" -p 1 --deps discovered-from:<parent-id>`
5. **Complete**: `bd close <id> --reason "Done"`

### Auto-Sync

bd automatically syncs via Dolt:

- Each write auto-commits to Dolt history
- Use `bd dolt push`/`bd dolt pull` for remote sync
- No manual export/import needed!

### Important Rules

- ✅ Use bd for standalone or substantial task tracking
- ✅ Skip bd for small in-session followups and direct adjustments to active work
- ✅ Always use `--json` flag for programmatic use
- ✅ Link discovered work with `discovered-from` dependencies
- ✅ Check `bd ready` before asking "what should I work on?"
- ❌ Do NOT create markdown TODO lists
- ❌ Do NOT use external issue trackers
- ❌ Do NOT duplicate tracking systems

For more details, see README.md and docs/QUICKSTART.md.

## Landing the Plane (Session Completion)

**When ending a work session**, you MUST complete ALL steps below. Work is NOT complete until `git push` succeeds.

**MANDATORY WORKFLOW:**

1. **File issues for remaining work** - Create issues for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **PUSH TO REMOTE** - This is MANDATORY when the worktree is clean for the
   files you touched:
   ```bash
   git status --short --branch
   git pull
   git push
   git status  # MUST show "up to date with origin"
   ```
   Do not use `git pull --rebase` unless Ariel explicitly asks for it. If
   `git status` shows unrelated local changes, do not pull over them. If
   `git pull` reports conflicts, divergence, or uncertainty about local vs.
   remote changes, stop and ask Ariel how to proceed.
5. **Clean up** - Clear stashes, prune remote branches
6. **Verify** - All changes committed AND pushed
7. **Hand off** - Provide context for next session

**CRITICAL RULES:**
- Work is NOT complete until `git push` succeeds
- NEVER stop before pushing - that leaves work stranded locally
- NEVER say "ready to push when you are" - YOU must push
- If push fails because the branch diverged or conflicts are possible, ask Ariel
  before choosing whether local or remote history should win

<!-- END BEADS INTEGRATION -->
