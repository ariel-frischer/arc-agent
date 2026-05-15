# System Design Benchmark Comparison

Date scored: 2026-05-15

This report compares `arc-agent` against three installed public skills using the
two benchmark prompts:

- YouTube core video platform: upload, transcoding, metadata search, playback
  delivery, and CDN cache behavior.
- Multi-channel notification system: event ingestion, preferences, fanout,
  retries, digests, and observability for email, push, and SMS.

All six public-skill Mermaid diagrams rendered successfully with `mmdc`. Both
`arc-agent` generated workspaces passed `go run ./cmd/arc-agent validate`.

## Rubric

Scores are 1-5, where 5 is strongest. The total is out of 40.

| Dimension | What Was Scored |
| --- | --- |
| Scope control | Respects inclusions/exclusions and avoids unrelated product areas. |
| Requirements quality | Functional requirements, NFRs, assumptions, and constraints. |
| Architecture quality | Service boundaries, data flow, storage choices, operational boundaries. |
| API/data model quality | Practical APIs/entities/schemas with enough detail to critique. |
| Scale/reliability | Bottlenecks, retries, backpressure, failure modes, observability. |
| Trade-offs | Names alternatives and consequences explicitly. |
| Diagram quality | Mermaid readability, focus, renderability, consistency with text. |
| Artifact discipline | Completeness, organization, reproducibility, validation friendliness. |

## Overall Ranking

| Rank | System | Average | Summary |
| ---: | --- | ---: | --- |
| 1 | Anthropic `system-design` | 36.3 / 40 | Best narrative design depth. Strong APIs, data models, trade-offs, and scale analysis. |
| 2 | `arc-agent` | 35.3 / 40 | Best artifact discipline and deterministic validation. More concise than the skills, but structurally consistent. |
| 3 | AJ Geddes `architecture-diagrams` | 34.0 / 40 | Strong C4/container framing and honest score notes. Slightly weaker on production completeness. |
| 4 | Softaworks `mermaid-diagrams` | 33.8 / 40 | Best diagram-first output. Good design notes, but naturally less complete as an end-to-end system design workflow. |

## Score Matrix

### YouTube Core Video

| System | Scope | Req | Arch | API/Data | Scale | Trade-offs | Diagram | Artifacts | Total |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `arc-agent` | 5.0 | 4.0 | 4.5 | 4.5 | 4.5 | 4.0 | 4.0 | 5.0 | 35.5 |
| Anthropic `system-design` | 4.5 | 4.5 | 4.5 | 4.5 | 4.8 | 4.8 | 4.2 | 4.5 | 36.3 |
| Softaworks `mermaid-diagrams` | 4.5 | 4.0 | 4.2 | 3.8 | 4.0 | 4.0 | 4.8 | 4.2 | 33.5 |
| AJ Geddes `architecture-diagrams` | 4.5 | 4.0 | 4.3 | 4.0 | 4.0 | 4.2 | 4.7 | 4.0 | 33.7 |

### Notifications

| System | Scope | Req | Arch | API/Data | Scale | Trade-offs | Diagram | Artifacts | Total |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `arc-agent` | 5.0 | 4.2 | 4.4 | 4.5 | 4.4 | 4.1 | 4.2 | 5.0 | 35.8 |
| Anthropic `system-design` | 4.8 | 4.6 | 4.5 | 4.5 | 4.5 | 4.8 | 4.2 | 4.4 | 36.3 |
| Softaworks `mermaid-diagrams` | 4.5 | 4.0 | 4.2 | 3.8 | 4.2 | 4.2 | 4.9 | 4.4 | 34.2 |
| AJ Geddes `architecture-diagrams` | 4.5 | 4.3 | 4.4 | 4.2 | 4.2 | 4.5 | 4.7 | 4.3 | 35.1 |

## Key Findings

`arc-agent` is the most reproducible workflow. It emits a predictable artifact
set, validates YAML and Mermaid, tracks stage completion, and gives us structured
requirements, entities, API, HLD, deep dives, and diagram artifacts. The output
is shorter than the skill-based reports, but much easier to validate and compare.

Anthropic `system-design` produced the best free-form system design documents.
Both outputs had strong API sections, data models, reliability patterns, and
explicit trade-off analysis. Its weakness is artifact discipline: it relies on
prompt compliance instead of schemas or staged validation.

Softaworks `mermaid-diagrams` did what the skill promises. It produced the most
diagram-oriented outputs, especially the C4 container diagrams. The surrounding
design notes were good, but API and data-model depth lagged the system-design
skill and `arc-agent`.

AJ Geddes `architecture-diagrams` was a strong middle ground. It generated clear
C4/container-style designs and useful risk notes. The YouTube output was honest
about missing auth, abuse detection, DRM, cost modeling, and observability, which
reduced production-readiness score but improved trust in the output.

## Prompt-Level Notes

### YouTube Core Video

Anthropic won the narrative depth. It covered YouTube-scale assumptions, upload,
transcoding, playback, search, data model, CDN behavior, and many practical gaps.

`arc-agent` produced the most disciplined artifact set. Its deep dives on
transcoding scale, CDN origin shielding, and search sharding were directly tied
to FR/NFR IDs. The main gap is density: the final `DESIGN.md` summarizes strong
YAML artifacts but does not expose as much detailed reasoning as Anthropic.

Softaworks produced the cleanest diagram-first package. It used C4 containers and
clear CDN/transcode/search boundaries, but its score notes called out missing
moderation, thumbnail detail, ACL enforcement, telemetry, DR, and DB backup.

AJ Geddes produced a readable C4 architecture and strong self-critique. It was
slightly weaker than Softaworks on visual polish but better at surfacing gaps and
risks.

### Notifications

Anthropic again had the strongest end-to-end design depth. It gave detailed gRPC
APIs, PostgreSQL/Redis/Kafka models, throughput assumptions, alerts, trade-offs,
and security/privacy gaps.

`arc-agent` was compact but well structured. It cleanly separated ingest,
preferences, fanout, delivery state, retry behavior, digest scheduling, and
observability. The entity/API artifacts make it easiest to test downstream.

AJ Geddes performed especially well here. Its notifications output included a
solid component model, channel isolation, retry/DLQ handling, digest pipeline,
OpenTelemetry/Grafana observability, and a useful self-score.

Softaworks generated the best diagram for quickly understanding the system. Its
notes were practical, but it did not go as deep into API contracts and data
schemas as Anthropic or `arc-agent`.

## Recommendations For `arc-agent`

1. Add richer final-report rendering from the existing YAML artifacts. The
   underlying `arc-agent` artifacts contain useful structure, but the rendered
   `DESIGN.md` is terse compared with Anthropic.
2. Add a dedicated trade-off section to generated artifacts and `DESIGN.md`.
   The public skills consistently make decision alternatives easier to review.
3. Add optional `SCORE_NOTES.md` generation. The skill outputs were strongest
   when they explicitly listed gaps, risks, and assumptions.
4. Improve diagram prompt guidance toward C4/container diagrams. `arc-agent`
   diagrams validated cleanly, but the C4-style skill diagrams were easier to
   scan.
5. Keep schema validation as the differentiator. The benchmark exposed repeated
   YAML scalar issues during generation; `arc-agent` catching and repairing
   those is a real product advantage.

## Verdict

For one-off design brainstorming, Anthropic `system-design` produced the richest
documents. For a repeatable CLI/library that generates comparable, validated
design workspaces, `arc-agent` is already the strongest foundation.

The most useful future direction is not to copy a public skill wholesale. It is
to bring their best narrative pieces into `arc-agent`'s validated pipeline:
explicit trade-offs, richer rendered markdown, C4-style diagram guidance, and a
first-class gaps/risks/assumptions artifact.
