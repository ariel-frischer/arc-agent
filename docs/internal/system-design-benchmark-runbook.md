# System Design Benchmark Runbook

Date prepared: 2026-05-15

This runbook prepares comparable prompts for benchmarking `arc-agent` against
public system-design and diagram skills.

This is an experimental maintainer-only scorecard, not a production benchmark
suite. It currently covers two fixed prompts and assumes outputs have already
been generated or collected. Use it for rough regression signals and comparison
notes, not as a product-facing quality claim.

## Repeatable Scorecard

After generating or collecting benchmark outputs, write the deterministic
scorecard:

```bash
make benchmark
```

Equivalent direct command:

```bash
go run -tags dev ./cmd/arc-agent benchmark evaluate --root . --out benchmark/scorecard.json --no-mermaid
```

The benchmark command is compiled only in dev builds. It is not present in
normal production binaries and is not part of standard workflow generation,
validation, rendering, or release builds.

Omit `--no-mermaid` when `mmdc` from `@mermaid-js/mermaid-cli` is installed and
you want public-skill `diagram.mmd` files parsed as part of the scorecard.
`arc-agent` workspaces are validated with the built-in workspace validator in
both modes; `--no-mermaid` skips only the external Mermaid parse.

The scorecard records one row per fixed prompt and system:

- validation status (`arc-agent` workspace validation or public-skill Mermaid
  validation)
- artifact completeness against the expected file set
- word and diagram counts for regression tracking
- deterministic coverage scores for scope, requirements, architecture,
  API/data model, scale/reliability, trade-offs, diagram, artifacts, and
  validation

Use the numeric scores to spot regressions between runs. They are comparable
heuristics, not a subjective design-quality verdict; keep the manual comparison
report for qualitative review.

## Arc-Agent Baseline Runs

Two DeepSeek-backed workspaces were generated with:

```bash
go run ./cmd/arc-agent new \
  "Design YouTube core video platform: upload, transcoding, metadata search, playback delivery, and CDN cache behavior. Exclude recommendations, comments, live streaming, monetization, and creator analytics." \
  --out designs/youtube-core-video \
  --model opencode-go/deepseek-v4-pro \
  --max-steps 50 \
  --deep-dives

go run ./cmd/arc-agent new \
  "Design a multi-channel notification system: event ingestion, user preferences, fanout, delivery retries, digests, and observability for email, push, and SMS. Exclude marketing campaign authoring and analytics dashboards." \
  --out designs/notifications \
  --model opencode-go/deepseek-v4-pro \
  --max-steps 50 \
  --deep-dives
```

Use these validation checks after generation:

```bash
go run ./cmd/arc-agent validate designs/youtube-core-video
go run ./cmd/arc-agent validate designs/notifications
```

If Mermaid CLI is unavailable, use `--no-mermaid` for the comparison pass and
record that the external Mermaid parser was skipped:

```bash
go run ./cmd/arc-agent validate --no-mermaid designs/youtube-core-video
go run ./cmd/arc-agent validate --no-mermaid designs/notifications
```

## Public Skill Setup

Installed top-three skills:

```bash
npx skills add https://github.com/anthropics/knowledge-work-plugins --skill system-design -g -y
npx skills add https://github.com/softaworks/agent-toolkit --skill mermaid-diagrams -g -y
npx skills add https://github.com/aj-geddes/useful-ai-prompts --skill architecture-diagrams -g -y
```

Optional follow-up installs from the comparison note:

```bash
npx skills add https://github.com/anthropics/knowledge-work-plugins --skill architecture -g -y
npx skills add https://github.com/jwynia/agent-skills --skill system-design -g -y
```

Use isolated output directories so each skill's output can be scored separately:

```bash
mkdir -p benchmark/skills/{anthropic-system-design,softaworks-mermaid,aj-geddes-architecture-diagrams}/{youtube-core-video,notifications}
```

## OpenCode Commands

Run these from the repo root. Each command uses the same DeepSeek model as the
`arc-agent` baseline and asks OpenCode to activate one installed skill.

### Anthropic System Design

```bash
opencode run -m opencode-go/deepseek-v4-pro "$(cat <<'PROMPT'
Use the system-design skill.

Create a production-grade system design for:
Design YouTube core video platform: upload, transcoding, metadata search,
playback delivery, and CDN cache behavior. Exclude recommendations, comments,
live streaming, monetization, and creator analytics.

Write outputs under:
benchmark/skills/anthropic-system-design/youtube-core-video/

Required outputs:
- DESIGN.md with functional requirements, non-functional requirements,
  constraints/assumptions, high-level architecture, APIs, data model,
  scale/reliability analysis, and explicit trade-offs.
- diagram.mmd with a Mermaid architecture diagram.
- SCORE_NOTES.md with self-identified gaps, risks, and assumptions.
PROMPT
)"

opencode run -m opencode-go/deepseek-v4-pro "$(cat <<'PROMPT'
Use the system-design skill.

Create a production-grade system design for:
Design a multi-channel notification system: event ingestion, user preferences,
fanout, delivery retries, digests, and observability for email, push, and SMS.
Exclude marketing campaign authoring and analytics dashboards.

Write outputs under:
benchmark/skills/anthropic-system-design/notifications/

Required outputs:
- DESIGN.md with functional requirements, non-functional requirements,
  constraints/assumptions, high-level architecture, APIs, data model,
  scale/reliability analysis, and explicit trade-offs.
- diagram.mmd with a Mermaid architecture diagram.
- SCORE_NOTES.md with self-identified gaps, risks, and assumptions.
PROMPT
)"
```

### Softaworks Mermaid Diagrams

```bash
opencode run -m opencode-go/deepseek-v4-pro "$(cat <<'PROMPT'
Use the mermaid-diagrams skill.

Create a clear architecture diagram and supporting design notes for:
Design YouTube core video platform: upload, transcoding, metadata search,
playback delivery, and CDN cache behavior. Exclude recommendations, comments,
live streaming, monetization, and creator analytics.

Write outputs under:
benchmark/skills/softaworks-mermaid/youtube-core-video/

Required outputs:
- DESIGN.md with concise requirements, architecture, data flow, scale concerns,
  reliability concerns, and trade-offs.
- diagram.mmd with a renderable Mermaid architecture diagram.
- SCORE_NOTES.md with self-identified gaps, risks, and assumptions.
PROMPT
)"

opencode run -m opencode-go/deepseek-v4-pro "$(cat <<'PROMPT'
Use the mermaid-diagrams skill.

Create a clear architecture diagram and supporting design notes for:
Design a multi-channel notification system: event ingestion, user preferences,
fanout, delivery retries, digests, and observability for email, push, and SMS.
Exclude marketing campaign authoring and analytics dashboards.

Write outputs under:
benchmark/skills/softaworks-mermaid/notifications/

Required outputs:
- DESIGN.md with concise requirements, architecture, data flow, scale concerns,
  reliability concerns, and trade-offs.
- diagram.mmd with a renderable Mermaid architecture diagram.
- SCORE_NOTES.md with self-identified gaps, risks, and assumptions.
PROMPT
)"
```

### AJ Geddes Architecture Diagrams

```bash
opencode run -m opencode-go/deepseek-v4-pro "$(cat <<'PROMPT'
Use the architecture-diagrams skill.

Create C4/container-style architecture outputs for:
Design YouTube core video platform: upload, transcoding, metadata search,
playback delivery, and CDN cache behavior. Exclude recommendations, comments,
live streaming, monetization, and creator analytics.

Write outputs under:
benchmark/skills/aj-geddes-architecture-diagrams/youtube-core-video/

Required outputs:
- DESIGN.md with functional requirements, non-functional requirements,
  containers/components, data stores, key flows, scale/reliability analysis,
  and explicit trade-offs.
- diagram.mmd with one renderable Mermaid architecture diagram.
- SCORE_NOTES.md with self-identified gaps, risks, and assumptions.
PROMPT
)"

opencode run -m opencode-go/deepseek-v4-pro "$(cat <<'PROMPT'
Use the architecture-diagrams skill.

Create C4/container-style architecture outputs for:
Design a multi-channel notification system: event ingestion, user preferences,
fanout, delivery retries, digests, and observability for email, push, and SMS.
Exclude marketing campaign authoring and analytics dashboards.

Write outputs under:
benchmark/skills/aj-geddes-architecture-diagrams/notifications/

Required outputs:
- DESIGN.md with functional requirements, non-functional requirements,
  containers/components, data stores, key flows, scale/reliability analysis,
  and explicit trade-offs.
- diagram.mmd with one renderable Mermaid architecture diagram.
- SCORE_NOTES.md with self-identified gaps, risks, and assumptions.
PROMPT
)"
```

After each run, validate generated Mermaid when present:

```bash
mmdc -q -i benchmark/skills/<skill-name>/<design>/diagram.mmd -o /tmp/<skill-name>-<design>.svg
```

## Normalized Prompts

Use the same system scope for every tool. Ask each skill to write Markdown and
Mermaid outputs into its assigned directory.

### YouTube Core Video

```text
Use your system-design workflow to create a production-grade system design for:

Design YouTube core video platform: upload, transcoding, metadata search,
playback delivery, and CDN cache behavior. Exclude recommendations, comments,
live streaming, monetization, and creator analytics.

Write outputs under:
benchmark/skills/<skill-name>/youtube-core-video/

Required outputs:
- DESIGN.md with functional requirements, non-functional requirements,
  constraints/assumptions, high-level architecture, APIs, data model,
  scale/reliability analysis, and explicit trade-offs.
- diagram.mmd with a Mermaid architecture diagram.
- SCORE_NOTES.md with self-identified gaps, risks, and assumptions.
```

### Notifications

```text
Use your system-design workflow to create a production-grade system design for:

Design a multi-channel notification system: event ingestion, user preferences,
fanout, delivery retries, digests, and observability for email, push, and SMS.
Exclude marketing campaign authoring and analytics dashboards.

Write outputs under:
benchmark/skills/<skill-name>/notifications/

Required outputs:
- DESIGN.md with functional requirements, non-functional requirements,
  constraints/assumptions, high-level architecture, APIs, data model,
  scale/reliability analysis, and explicit trade-offs.
- diagram.mmd with a Mermaid architecture diagram.
- SCORE_NOTES.md with self-identified gaps, risks, and assumptions.
```

## Skill-Specific Prompt Notes

| Skill | How to use it for a fair run |
| --- | --- |
| `anthropics/knowledge-work-plugins:system-design` | Use as the primary end-to-end design workflow. Ask it to include diagrams and revisit points. |
| `softaworks/agent-toolkit:mermaid-diagrams` | Pair it with an existing design prompt and emphasize `diagram.mmd`; it is diagram-first, so score it mainly on visual architecture quality. |
| `aj-geddes/useful-ai-prompts:architecture-diagrams` | Ask for C4/container/data-flow views and a single final Mermaid architecture diagram. Score its diagram structure and clarity. |
| `anthropics/knowledge-work-plugins:architecture` | Ask for both an ADR-style trade-off analysis and a system design review. Score decision quality more than artifact breadth. |
| `jwynia/agent-skills:system-design` | Ask it to persist design context, component map, ADRs, walking skeleton, and final design doc under the assigned directory. |

## Suggested Scoring Rubric

Score each output from 1 to 5:

| Dimension | What to check |
| --- | --- |
| Scope control | Respects inclusions/exclusions and avoids wandering into unrelated product areas. |
| Requirements quality | Clear functional/NFR coverage, assumptions, and explicit constraints. |
| Architecture quality | Coherent services, data flow, storage choices, and operational boundaries. |
| API/data model quality | Realistic APIs/entities with enough detail to implement or critique. |
| Scale/reliability | Handles bottlenecks, retries, backpressure, failure modes, and observability. |
| Trade-offs | Names alternatives and consequences instead of presenting one answer as obvious. |
| Diagram quality | Mermaid is readable, focused, renderable, and consistent with the text. |
| Artifact discipline | Files are complete, organized, and easy to compare across systems. |

Keep raw outputs unchanged. Put reviewer notes in a separate final report so the
benchmark remains reproducible.
