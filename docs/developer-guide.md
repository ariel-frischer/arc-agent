# Developer Guide

This guide documents the internal structure of `arc-agent` for contributors.
Runtime behavior should stay deterministic outside the agent boundary: provider
CLIs may generate text, but validation, rendering, resume decisions, and file
contracts are owned by Go code.

## Package Boundaries

```text
cmd/arc-agent/       Cobra command layer.
internal/agent/      Provider CLI command construction and execution.
internal/config/     User config loading and defaults.
internal/version/    Build metadata.
internal/workflow/   Planning, stage orchestration, prompts, repair, manifest state.
pkg/arcagent/        Public artifact contracts, validation, rendering.
```

Boundary rules:

- Keep Cobra files thin: parse flags, load config, call `internal/workflow` or
  `pkg/arcagent`, and format command-level output.
- Keep provider-specific process behavior in `internal/agent`.
- Keep stage order, prompt assembly, retry, resume, and manifest mutation in
  `internal/workflow`.
- Keep schemas, artifact filenames, validation, and rendering in
  `pkg/arcagent`.
- Do not let generated agent output bypass `pkg/arcagent` validation.

## Agent Runtime Integration Decision

`arc-agent` intentionally drives coding agents through their CLI or local agent
server protocols instead of replacing them with model API SDK calls. The
workflow depends on provider-owned agent behavior: workspace file edits,
permissions, sandboxing, non-interactive execution, streamed progress, and the
provider's own session/tool loop. Plain model SDKs are useful for direct API
calls, but using them here would require `arc-agent` to reimplement each
provider's coding-agent harness.

Provider sandboxing and workspace isolation behavior is documented in
[Agent Sandboxing](agent-sandboxing.md). Keep that page in sync when changing
command construction in `internal/agent` or isolation behavior in
`internal/workflow`.

Current library landscape as of 2026-05-15:

| Provider | Available Go library | Fit for `arc-agent` |
|---|---|---|
| OpenCode | `github.com/sst/opencode-sdk-go` provides a generated Go client for the OpenCode REST API. Official OpenCode docs emphasize the JS/TS SDK (`@opencode-ai/sdk`) for programmatic control. | Worth evaluating only if `arc-agent` moves from one-shot `opencode run` calls to managing a long-running OpenCode server/session. |
| Codex | `github.com/openai/openai-go` is the official OpenAI API SDK, not a Codex agent runtime. The official Codex SDK is TypeScript (`@openai/codex-sdk`) and wraps the `codex` CLI over JSONL stdio. Unofficial Go wrappers such as `github.com/k1LoW/codex-agent-sdk-go` exist. | Keep using `codex exec --json` unless a stable official Go Codex agent SDK appears or a specific feature requires the app-server protocol. |
| Claude | `github.com/anthropics/anthropic-sdk-go` is the official Anthropic API SDK. The Claude Agent SDK is officially Python and TypeScript, not Go. | Keep using `claude -p` for Claude Code behavior. Replacing it with the Go API SDK would require implementing tool execution, file edits, permissions, and the agent loop. |

When adding a provider, prefer a subprocess/server adapter in `internal/agent`
unless the available SDK exposes the full coding-agent runtime, not just model
completion or chat APIs. Keep the adapter boundary narrow: command construction,
validation, version detection, stream formatting, and permission mapping belong
there; artifact contracts and validation stay in `pkg/arcagent`.

## Workflow Execution

`arc-agent new` follows this path:

1. `cmd/arc-agent/new.go` loads config and builds `workflow.PlanOptions`.
2. `workflow.Plan` normalizes the prompt, output path, model, step budget,
   retry count, resume stage, and stage list.
3. `workflow.Run` creates the workspace and either loads an existing manifest or
   creates a new one.
4. Resume logic validates completed generated artifacts before deciding where to
   start.
5. Each runnable generated stage renders a prompt from
   `internal/workflow/prompts/*.md`.
6. `internal/agent` selects the configured provider and runs the provider CLI,
   defaulting to `opencode run`.
7. The stage artifact is validated by `pkg/arcagent`.
8. On validation failure, `internal/workflow/repair.go` renders the repair
   prompt with validation errors and retries up to `--max-retries`.
9. Completed workspaces render `DESIGN.md` and `diagram.mmd`.

The manifest stage and assemble stage are not agent-generated. The manifest is
written by the CLI; assemble is represented by render functions.

## Stage Definitions

Stage order is defined in `internal/workflow/stage.go`.

Default generated stages:

```text
requirements -> entities -> api -> high-level-design -> diagram
```

When `--deep-dives` is set, `deep-dives` is inserted before `diagram` and the
diagram stage depends on it.

When adding or changing a stage, update these areas together:

- `internal/workflow/stage.go` for order, dependencies, artifact path, and
  prompt template.
- `internal/workflow/prompts/<stage>.md` for the agent contract.
- `pkg/arcagent/artifact.go` for canonical filenames and source artifact lists.
- `pkg/arcagent/schema_requirements.go` or equivalent schema structs.
- `pkg/arcagent/validate.go` for single-artifact and cross-artifact validation.
- `pkg/arcagent/render.go` if rendered output should include the new data.
- Tests next to the changed behavior and fixtures under `pkg/arcagent/testdata`.
- `docs/artifacts.md` and `docs/usage.md`.

## Prompt Contracts

Prompt templates use `[% %]` delimiters:

```text
[% .ArtifactPath %]
[% .MaxSteps %]
[% .PriorContext %]
[% .UserPrompt %]
```

`workflow.RenderStagePrompt` prepends the shared Hello Interview context,
adds prompt operating rules, injects deterministic reference cards selected from
the user prompt, validates prior dependency artifacts, and then injects prior
YAML verbatim. The operating rules encode instruction priority, source-of-truth
handling, conflict resolution, and private reasoning/output-only behavior.
Reference cards live in `internal/workflow/reference_context.go` and summarize
reusable Hello Interview-style patterns such as scaling reads, large blobs,
contention, realtime updates, search, and long-running tasks. Keep them compact:
the goal is to give each non-interactive stage enough domain pattern context
without making the agent search external docs or depend on skills at runtime.

Prompt templates should tell the agent to write exactly one expected artifact
and run `arc-agent validate <artifact>` before claiming completion.

Do not rely on prompt wording for correctness. Any rule that matters should be
enforced in `pkg/arcagent`.

## Validation Model

Validation has three layers:

| Layer | Function | Purpose |
|---|---|---|
| Single file | `ValidateFile` | YAML syntax, schema fields, Mermaid syntax for `.mmd` and diagram YAML. |
| Source workspace | `ValidateWorkspaceSources` | Source artifacts and cross-artifact references; ignores rendered files. |
| Full workspace | `ValidateWorkspace` | Source workspace plus rendered Mermaid syntax when `diagram.mmd` exists. |

Cross-artifact validation is intentionally conservative:

- API endpoint groups reference requirement IDs from requirements.
- API endpoint responses reference entities, `<Entity>Page`, or custom
  `*Response` names.
- High-level solution progression references requirement IDs.
- Deep dives reference requirement IDs.
- Diagram referenced components match high-level design component names.

Mermaid validation shells out to `mmdc`. Missing `mmdc` is a validation failure,
not a silent skip.

## Resume Semantics

`workflow.Run` aligns a plan with an existing manifest unless `--restart` is
set. This preserves whether a workspace originally included deep dives.

Resume decisions are:

- `--from-stage`: load the manifest and require all dependencies for that stage
  to be complete and valid.
- `--restart`: create a fresh manifest and run all generated stages.
- Existing workspace: scan generated stages in order and resume from the first
  non-complete or invalid stage.
- Complete workspace: run no agent stages and render outputs.

When changing resume behavior, add tests for both manifest status and artifact
validity. The important invariant is that completed status alone is not enough;
the artifact must still validate.

## Rendering

Rendering is deterministic and belongs in `pkg/arcagent/render.go`.

`RenderMarkdown` and `RenderMermaid` both call `ValidateWorkspaceSources`
before loading artifacts. This lets regeneration proceed even when stale
rendered files are missing or invalid.

Keep rendered output stable. Tests should compare exact strings or exact files
when practical.

## Testing

Use focused tests near the package that owns the behavior:

| Area | Preferred Test Location |
|---|---|
| CLI flags and command output | `cmd/arc-agent/*_test.go` |
| OpenCode command construction | `internal/agent/*_test.go` |
| Planning, prompt context, resume, repair | `internal/workflow/*_test.go` |
| Artifact validation and rendering | `pkg/arcagent/*_test.go` |
| Workspace fixtures | `pkg/arcagent/testdata/` |

Common local checks:

```bash
make format
make test
make lint
make build
```

GitHub Actions runs `make test`, `make lint`, `make build`, then validates
release packaging with `goreleaser check` and a snapshot dry-run. Branch
pipelines never publish release artifacts.

Release publishing is tag-driven:

1. Promote and sync the changelog locally with `chlog release <version>` and
   `chlog sync`, then commit `CHANGELOG.yaml` and `CHANGELOG.md`.
2. Run `make prep-release VERSION=v<version>`. This requires a clean worktree,
   a leading-`v` semver tag, synced changelog files, existing release notes for
   the requested version, local test/lint/build success, and a non-publishing
   GoReleaser snapshot dry-run.
3. Run `make release VERSION=v<version>` to rerun the same gate, create the
   annotated tag, push it to `origin`, and push the branch plus tag to `github`
   when that remote is configured.
4. GitHub Actions runs the release workflow for matching semver tags, extracts
   notes from `CHANGELOG.yaml`, and executes `goreleaser release --clean` with
   the repository-scoped `GITHUB_TOKEN`.

The CI jobs leave optional rendering tools (`mmdc`, `excalirender`) out of the
base environment: tests assert the missing-validator behavior and skip
Mermaid-layout render checks unless `mmdc` is present. Install those tools
locally for full rendering verification.

For validation regressions, add the smallest fixture under
`pkg/arcagent/testdata/invalid/<case>` or extend the valid `bitly` workspace
only when the shared sample contract changes.

## Extension Checklist

Before landing a workflow or artifact change:

- The CLI command remains a thin wrapper.
- Agent output is validated before it affects later stages.
- Resume behavior is covered by tests.
- Public `pkg/arcagent` APIs are added only when library consumers need them.
- Artifact docs match struct tags and validation rules.
- README examples still match command defaults.
