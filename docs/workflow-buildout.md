# Workflow Buildout

This document tracks the work needed to turn `arc-agent` from a scaffolded CLI
with an OpenCode runner into a full agentic system design workflow.

## Product Goal

Given a system design prompt, `arc-agent` should generate validated architecture
artifacts using the Hello Interview delivery framework:

```bash
arc-agent new "Design a URL shortener like Bitly" --out designs/bitly
arc-agent validate designs/bitly
arc-agent render designs/bitly --format markdown
```

MVP output:

```text
designs/bitly/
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

## Relevant Skills

Invoke these skills while building the workflow:

| Skill | Use When |
|---|---|
| `hello-interview-arch` | Defining delivery stages, prompts, markdown shape, Bad/Good/Great structure, and diagram conventions. |
| `opencode` | Adjusting OpenCode non-interactive execution, model selection, command flags, and runtime troubleshooting. |
| `test-driven-development` | Adding each workflow command, schema, validator, and retry behavior. |
| `systematic-debugging` | Investigating failed workflow runs, invalid YAML, agent execution errors, or flaky validation. |
| `software-architecture` | Deciding package boundaries between CLI commands, workflow orchestration, schemas, validation, rendering, and agent integrations. |
| `beads-workflow` | Creating tracked tasks before multi-step implementation work or larger feature slices. |
| `polish` | Final hygiene after each implemented slice: changelog, docs, tests, lint, format, build. |

Useful local references:

| Reference | Purpose |
|---|---|
| `~/repos/autospec/internal/workflow/` | Retry loop, stage execution, validation-driven orchestration patterns. |
| `~/repos/autospec/internal/cliagent/` | Agent abstraction patterns for non-interactive CLI agents. |
| `~/repos/hello-interview/content/in-a-hurry/delivery.md` | Delivery framework source of truth. |
| `~/repos/hello-interview/content/problem-breakdowns/` | Worked examples to shape expected output quality. |

## Defaults

Current agent runtime:

```bash
opencode run -m opencode/minimax-m2.5-free "<prompt>"
```

Current CLI checks:

```bash
arc-agent agent doctor
arc-agent agent run --dry-run --max-steps 3 "Design a URL shortener like Bitly"
arc-agent validate designs/bitly
arc-agent validate designs/bitly/diagram.mmd
```

Mermaid validation requires `mmdc` from `@mermaid-js/mermaid-cli`.

Default settings:

```yaml
agent_preset: opencode
model: opencode/minimax-m2.5-free
max_steps: 50
```

## Command Surface

### `arc-agent new`

Create a design workspace and execute the full workflow.

```bash
arc-agent new "<prompt>" --out designs/<slug>
```

Flags:

| Flag | Default | Purpose |
|---|---:|---|
| `--out` | derived from prompt | Output directory. |
| `--model` | config/default | Override OpenCode model. |
| `--max-steps` | `50` | Per-stage prompt-level step budget. |
| `--max-retries` | `2` | Validation repair attempts per stage. |
| `--from-stage` | empty | Resume from a named stage. |
| `--restart` | `false` | Ignore existing workflow state and start over. |
| `--dry-run` | `false` | Print planned stages and agent commands without execution. |

When `--out` already contains `arc.yaml`, plain reruns load the existing
manifest, validate completed artifacts, and resume at the first pending,
running, failed, or invalid generated stage. The CLI prints the selected resume
point before running any stage.

### `arc-agent validate`

Validate one file or a whole design directory.

```bash
arc-agent validate designs/bitly
arc-agent validate designs/bitly/01-requirements.yaml
arc-agent validate designs/bitly/diagram.mmd
```

Validation should be deterministic and not call an agent. YAML artifacts are
checked for syntax, schema rules, and cross-stage references. Mermaid blocks in
`06-diagram.yaml` and rendered `diagram.mmd` files are parsed with `mmdc`.

### `arc-agent inspect`

Summarize a design workspace without invoking an agent.

```bash
arc-agent inspect designs/bitly
arc-agent status designs/bitly --json
```

The output reports manifest stage counts and statuses, validation failures,
rendered output presence, the likely resume point, and the next action. The
resume point follows the generation resume rule: first generated stage that is
pending, running, failed, missing from the manifest, or marked complete but no
longer validates.

### `arc-agent render`

Render validated YAML artifacts into final outputs.

```bash
arc-agent render designs/bitly --format markdown
arc-agent render designs/bitly --format mermaid
```

MVP formats:

| Format | Output |
|---|---|
| `markdown` | `DESIGN.md` |
| `mermaid` | `diagram.mmd` |

### `arc-agent agent`

Existing runtime commands:

```bash
arc-agent agent doctor
arc-agent agent run "prompt"
```

Keep these as low-level primitives for debugging workflow sessions.

## Workflow Stages

Each stage runs as a separate non-interactive OpenCode session. The stage must
write one YAML artifact, run `arc-agent validate <artifact>` itself, and then
`arc-agent` validates the artifact again before proceeding.

| Order | Stage | Output | Depends On |
|---:|---|---|---|
| 0 | `manifest` | `arc.yaml` | prompt |
| 1 | `requirements` | `01-requirements.yaml` | `arc.yaml` |
| 2 | `entities` | `02-entities.yaml` | requirements |
| 3 | `api` | `03-api.yaml` | requirements, entities |
| 4 | `high-level-design` | `04-high-level-design.yaml` | requirements, entities, api |
| 5 | `deep-dives` | `05-deep-dives.yaml` | all prior design YAML |
| 6 | `diagram` | `06-diagram.yaml`, `diagram.mmd` | all prior design YAML |
| 7 | `assemble` | `DESIGN.md` | all validated YAML, Mermaid |

## Validation Loop

For each stage:

1. Build the stage prompt from the user prompt, selected Hello Interview
   reference cards, and prior validated YAML files.
2. Run one OpenCode session with the configured model and step budget.
3. Require the expected YAML file to exist.
4. Validate YAML syntax and schema.
5. Validate Mermaid syntax with `mmdc` for diagram artifacts and `.mmd` files.
6. Validate cross-stage references where applicable.
7. If valid, mark the stage complete and continue.
8. If invalid, run one repair prompt with validation errors.
9. If still invalid, stop with actionable errors.

The agent should never decide whether output is valid. The CLI owns validation.

## Reference Context

Stage prompts use three prompt-guidance layers:

- A compact shared rubric in `internal/workflow/hello_interview_context.go`.
- Prompt operating rules in `internal/workflow/hello_interview_context.go` for
  instruction priority, conflict handling, source hierarchy, and private
  reasoning.
- Deterministic reference cards in `internal/workflow/reference_context.go`.

Reference cards are selected from the original user prompt before each stage is
rendered. They summarize reusable patterns from the local Hello Interview
corpus, including URL shorteners, scaling reads, large blobs, Dropbox-style file
storage, long-running tasks, contention, realtime updates, and search indexes.
The selected cards are prompt context only; schema and cross-artifact correctness
still belong in validators. Stage agents should not depend on external doc
search, `kb`, web access, or skill invocation while producing artifacts.

## Prompt Templates

Prompts should live as versioned templates in source, likely under:

```text
internal/workflow/prompts/
  requirements.md
  entities.md
  api.md
  high_level_design.md
  deep_dives.md
  diagram.md
  repair.md
```

Common prompt rules:

```text
Work non-interactively.
Use at most <N> agent steps.
Write ONLY the requested artifact file.
Do not proceed to another stage.
Do not generate markdown unless this is the assemble stage.
Do not claim success unless the file was written.
```

### Requirements Prompt

Purpose: clarify the problem without designing the system yet.

Must produce:

- 3-5 functional requirements
- 3-5 non-functional requirements
- explicit CAP choice
- numeric latency targets
- throughput/scalability expectations
- durability requirements
- out-of-scope list
- assumptions

### Entities Prompt

Purpose: identify the core nouns/resources.

Must produce:

- 3-6 entities
- `User` unless explicitly out of scope
- consistent ID style
- relevant fields only
- no full database schema yet

### API Prompt

Purpose: define the public system interface.

Must produce:

- endpoint groups mapped to functional requirements
- REST by default
- cursor pagination for list endpoints
- `202` plus status URL for long-running operations
- no internal service-to-service APIs

### High-Level Design Prompt

Purpose: create the main architecture.

Must produce:

- components
- component rationale and lightweight operational concerns
- data stores
- request flows
- Bad/Good/Great solution progression for each functional requirement
- tradeoffs for each solution tier
- structured key decisions with rationale and tradeoffs
- tying-it-together summary

### Deep Dives Prompt

Purpose: harden the design against NFRs and failure modes.

Must produce 2-3 deep dives chosen from:

- scaling bottleneck
- latency target
- failure mode
- consistency concern
- cost control
- security/compliance concern
- concise review risks, gaps, and assumptions

### Diagram Prompt

Purpose: produce Mermaid first.

Must produce:

- Mermaid source as a YAML block scalar
- left-to-right primary flow
- explicit diagram intent constraints for one simple core architecture view
- numbered labels matching functional requirements
- async paths clearly marked
- storage/cache/queue/CDN/worker nodes where relevant

### Assemble Prompt

This stage may not need an agent for MVP. Prefer deterministic rendering from
validated YAML first. Use an agent only if deterministic rendering produces
low-quality prose.

Required markdown order:

1. Understanding the Problem
2. Functional Requirements
3. Non-Functional Requirements
4. Out of Scope
5. Core Entities
6. API or System Interface
7. High-Level Design
8. Mermaid Diagram
9. Potential Deep Dives
10. Design Review
11. Key Decisions

## YAML Schemas

Schema definitions should be Go structs plus validation functions. Avoid adding
JSON Schema until there is a concrete need for external schema consumption.

Likely package layout:

```text
pkg/arcagent/
  artifact.go
  schema_requirements.go
  schema_entities.go
  schema_api.go
  schema_design.go
  schema_deep_dives.go
  schema_diagram.go
  validate.go
  render.go

internal/workflow/
  orchestrator.go
  stage.go
  prompts.go
  repair.go
```

Validation rules:

| Artifact | Required Checks |
|---|---|
| `arc.yaml` | prompt, slug, created time, tool version, stages list. |
| requirements | 3-5 FRs, 3-5 NFRs, CAP choice, numeric latency, out-of-scope. |
| entities | 3-6 entities, unique names, fields have names, IDs consistent. |
| api | endpoint methods/paths valid, grouped by FR IDs, return shapes present. |
| high-level design | all FRs covered, each has Bad/Good/Great, components referenced. |
| deep dives | 2-3 items, each maps to NFR or identified bottleneck. |
| diagram | Mermaid present, `mmdc` parse succeeds, references known components, valid fenced output renderable. |

## Resume and State

`arc-agent` should support resuming safely after a failed stage.

State should be explicit in `arc.yaml`:

```yaml
prompt: "Design a URL shortener like Bitly"
slug: bitly
agent:
  preset: opencode
  model: opencode/minimax-m2.5-free
  max_steps: 50
stages:
  - name: requirements
    status: complete
    artifact: 01-requirements.yaml
  - name: entities
    status: pending
    artifact: 02-entities.yaml
```

Do not infer state from file presence alone. File presence is a validation input,
not the workflow state source of truth.

## Tests To Add

Unit tests:

- OpenCode command construction.
- Stage prompt rendering.
- Artifact path planning.
- YAML schema validation per artifact.
- Cross-artifact validation.
- Deterministic markdown rendering.
- Mermaid file rendering.
- Resume behavior from `arc.yaml`.
- Repair prompt includes validation errors.

Integration tests:

- Full workflow with a fake agent binary that writes known valid YAML.
- Failed validation triggers two repair attempts by default.
- Exhausted repair attempts stop the workflow.
- `validate` works on single files and directories.
- `render` refuses invalid artifacts.

Smoke tests:

```bash
make test
make lint
make build
./bin/arc-agent agent doctor
./bin/arc-agent agent run --dry-run --max-steps 3 "Design a URL shortener like Bitly"
```

## Implementation Plan

### Slice 1: Artifact Schemas and Validation

- Add Go structs for all MVP YAML artifacts.
- Add per-artifact validation functions.
- Add `arc-agent validate` command.
- Add fixtures under `pkg/arcagent/testdata/valid` and `pkg/arcagent/testdata/invalid`.

Done when:

- `arc-agent validate <file>` works.
- `arc-agent validate <dir>` validates all expected files.
- Tests cover valid and invalid fixtures.

### Slice 2: Prompt and Stage Model

- Add stage definitions with names, output paths, dependencies, and prompt template.
- Add prompt renderer.
- Add repair prompt renderer.
- Add dry-run planning output for `arc-agent new --dry-run`.

Done when:

- `arc-agent new --dry-run "..."` prints all planned stages.
- Prompt rendering tests include prior YAML context.

### Slice 3: Workflow Orchestrator

- Add sequential stage runner.
- Use existing OpenCode runner for each stage.
- Validate after each stage.
- Add two repair attempts per stage by default.
- Update `arc.yaml` after each stage.

Done when:

- Fake-agent integration test runs all stages.
- Failed stage can be resumed with `--from-stage`.

### Slice 4: Deterministic Rendering

- Add markdown renderer from validated YAML.
- Add Mermaid renderer from `06-diagram.yaml`.
- Add `arc-agent render`.

Done when:

- `DESIGN.md` and `diagram.mmd` are reproducible from YAML.
- Rendering does not call an agent.

### Slice 5: Real Agent MVP

- Run a real OpenCode workflow on one small prompt.
- Capture common YAML failures.
- Tighten prompts and validators.
- Add docs with expected example output.

Done when:

- `arc-agent new "Design a URL shortener like Bitly"` produces all MVP artifacts.
- All artifacts pass `arc-agent validate`.
- `DESIGN.md` is readable and follows Hello Interview order.

### Slice 6: Excalidraw Later

Defer until Mermaid MVP is stable.

- Add `diagram.excalidraw` schema or renderer.
- Prefer `excalirender` for optional Excalidraw PNG/SVG exports.
- Keep Mermaid as the canonical intermediate diagram format.

## Open Questions

- Should `assemble` be fully deterministic, agent-polished, or both behind a flag?
- Should stage repair use the same model or optionally a stronger model?
- Should deterministic Hello Interview reference cards eventually be replaceable
  or supplemented by an external reference path or local FTS index?
- Should designs be stored under a default `designs/` directory or current directory?
- Should `arc-agent new` initialize a git commit per completed design?

## Non-Goals For MVP

- Excalidraw generation.
- Multi-agent parallel execution.
- Web UI.
- Agent model routing per stage.
- Full JSON Schema export.
- Automatic web research.
- Generating implementation specs or tasks.
