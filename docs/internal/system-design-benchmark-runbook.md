# System Design Benchmark Runbook

Date prepared: 2026-05-15

This runbook prepares comparable prompts for benchmarking `arc-agent` against
public system-design and diagram skills.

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

Install the reference skills from the comparison note:

```bash
npx skills add https://github.com/anthropics/knowledge-work-plugins --skill system-design -g -y
npx skills add https://github.com/softaworks/agent-toolkit --skill mermaid-diagrams -g -y
npx skills add https://github.com/aj-geddes/useful-ai-prompts --skill architecture-diagrams -g -y
npx skills add https://github.com/anthropics/knowledge-work-plugins --skill architecture -g -y
npx skills add https://github.com/jwynia/agent-skills --skill system-design -g -y
```

Use isolated output directories so each skill's output can be scored separately:

```bash
mkdir -p benchmark/skills/{anthropic-system-design,softaworks-mermaid,aj-geddes-architecture-diagrams,anthropic-architecture,jwynia-system-design}/{youtube-core-video,notifications}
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
