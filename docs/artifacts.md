# Artifact Contracts

`arc-agent` workspaces are file-based. The agent writes YAML source artifacts;
the CLI validates those artifacts and renders deterministic Markdown and Mermaid
outputs from them.

## Workspace Layout

Default workflow:

```text
designs/<slug>/
  arc.yaml
  01-requirements.yaml
  02-entities.yaml
  03-api.yaml
  04-high-level-design.yaml
  06-diagram.yaml
  diagram.mmd
  DESIGN.md
```

Optional deep-dives workflow:

```text
designs/<slug>/
  05-deep-dives.yaml
```

`05-deep-dives.yaml` is required only when the manifest includes the
`deep-dives` stage, which is controlled by `arc-agent new --deep-dives`.

## Source Artifacts

All source artifacts use `schema_version: "1.0"` except `arc.yaml`.

| File | Purpose | Produced By |
|---|---|---|
| `arc.yaml` | Manifest, stage status, agent settings, artifact paths. | CLI |
| `01-requirements.yaml` | Problem framing, functional and non-functional requirements, CAP choice, latency targets, assumptions. | Agent |
| `02-entities.yaml` | Core domain entities and fields. | Agent |
| `03-api.yaml` | Public system interface and endpoint groups. | Agent |
| `04-high-level-design.yaml` | Components, data stores, request flows, solution progression, key decisions. | Agent |
| `05-deep-dives.yaml` | Optional risk-focused deep dives tied to requirements. | Agent |
| `06-diagram.yaml` | Mermaid diagram title, description, source, and referenced components. | Agent |

Rendered artifacts:

| File | Source |
|---|---|
| `diagram.mmd` | `title` frontmatter plus `mermaid` field from `06-diagram.yaml` |
| `DESIGN.md` | Validated YAML workspace |
| `diagram.svg` | Optional Mermaid SVG render from `diagram.mmd` via `mmdc` |
| `diagram.png` | Optional Mermaid PNG render from `diagram.mmd` via `mmdc` |
| `diagram.excalidraw` | Optional editable Excalidraw scene rendered from Mermaid SVG geometry when available, with pure-Go fallback |
| `diagram.excalidraw.svg` | Optional Excalidraw SVG image export via `excalirender` |
| `diagram.excalidraw.png` | Optional Excalidraw PNG image export via `excalirender` |

## Manifest

`arc.yaml` records enough state for deterministic resume:

```yaml
prompt: Design a URL shortener like Bitly
slug: design-a-url-shortener-like-bitly
created: 2026-05-15T00:00:00Z
tool_version: 0.0.0
agent:
  preset: opencode
  name: opencode
  command: opencode
  model: opencode/minimax-m2.5-free
  max_steps: 50
stages:
  - name: manifest
    status: complete
    artifact: arc.yaml
    validation_result:
      status: pass
  - name: requirements
    status: pending
    artifact: 01-requirements.yaml
    dependencies:
      - manifest
```

Valid stage statuses are `pending`, `running`, `complete`, and `failed`.
Workspace validation requires generated source stages in the manifest to be
`complete`.

`arc-agent inspect <workspace>` reads the manifest plus validation state to show
the first pending, running, failed, missing, or invalid generated stage. The
same command also lists rendered output presence and prints the next action,
such as `arc-agent new --out <workspace> --from-stage api` or
`arc-agent render <workspace> --format all`. `arc-agent status` is an alias, and
`--json` emits the same summary for automation.

## Requirements

Required top-level fields:

```yaml
schema_version: "1.0"
problem: string
functional_requirements:
  - id: FR-1
    description: string
non_functional_requirements:
  - id: NFR-1
    category: latency
    description: string
    measurable_target: p95 under 200 ms
cap_choice:
  choice: CP
  rationale: string
latency_targets:
  - operation: string
    target: p95 under 200 ms
throughput: string
scalability: string
durability: string
out_of_scope: []
assumptions: []
```

Requirement IDs must be unique across functional and non-functional
requirements. Latency targets must include a numeric time value such as `200 ms`
or `1 second`.

## Entities

```yaml
schema_version: "1.0"
entities:
  - name: ShortURL
    description: string
    id_field: short_code
    fields:
      - name: destination_url
        type: string
        description: string
```

Entity names must be unique. API responses may reference entity names directly,
`<Entity>Page`, or a custom response ending in `Response`.

## API

```yaml
schema_version: "1.0"
interface_style: REST
endpoint_groups:
  - name: Link management
    requirement_ids: [FR-1]
    endpoints:
      - method: POST
        path: /links
        description: string
        request: CreateLinkRequest
        response: ShortURL
        status_codes: [201]
```

`interface_style` must be `REST`, `GraphQL`, or `gRPC`. Methods must be one of
`GET`, `POST`, `PUT`, `PATCH`, or `DELETE`. Each endpoint group must reference
known requirement IDs.

## High-Level Design

```yaml
schema_version: "1.0"
components:
  - name: API Gateway
    description: string
    responsibilities:
      - string
    rationale: string
    operational_concerns:
      - string
data_stores:
  - name: Links DB
    type: relational
    description: string
request_flows:
  - name: Create link
    steps:
      - string
solution_progression:
  - requirement_id: FR-1
    bad:
      summary: string
      tradeoffs: []
    good:
      summary: string
      tradeoffs: []
    great:
      summary: string
      tradeoffs: []
summary: string
key_decisions: []
```

Every solution progression item must reference a known requirement ID. Bad,
Good, and Great tiers must include at least one trade-off. Key decisions are
objects with `decision`, `rationale`, and `tradeoffs` so the final design keeps
alternatives and consequences reviewable without adding a separate ADR artifact.

## Deep Dives

```yaml
schema_version: "1.0"
deep_dives:
  - id: DD-1
    title: string
    addresses: [NFR-1]
    summary: string
    risks: []
    mitigations: []
review:
  risks: []
  gaps: []
  assumptions: []
```

Each `addresses` entry must reference a known requirement ID. The `review`
section is a concise wrap-up for cross-cutting risks, known gaps, and assumptions.

## Diagram

```yaml
schema_version: "1.0"
title: URL Shortener Architecture
intent:
  purpose: Show the single core left-to-right architecture.
  constraints:
    - Keep one simple flowchart LR view.
description: |
  Shows the primary request flow and storage dependencies.
mermaid: |
  flowchart LR
    Client --> API[API Gateway]
referenced_components:
  - API Gateway
notes: []
```

`title` and `description` are required. Descriptions should normally be 1-2
short paragraphs and may use up to 5 paragraphs for more complex prompts.
`intent` records the purpose and constraints for a single simple left-to-right
core architecture diagram; `arc-agent` does not generate separate detailed or C4
diagram modes in this contract.
`referenced_components` must match component names from
`04-high-level-design.yaml`. The Mermaid block is parsed with `mmdc`. Rendered
Markdown centers the title and shows the description in smaller text above the
diagram; `diagram.mmd` uses Mermaid title frontmatter.

## Validation Entry Points

Library consumers can validate and render through `pkg/arcagent`:

```go
report, err := arcagent.ValidateWorkspace("designs/bitly")
report, err := arcagent.ValidateFile("designs/bitly/03-api.yaml")
err := arcagent.RenderMarkdown("designs/bitly")
err := arcagent.RenderMermaid("designs/bitly")
err := arcagent.RenderSVG("designs/bitly")
err := arcagent.RenderPNG("designs/bitly")
err := arcagent.RenderExcalidraw("designs/bitly")
err := arcagent.RenderExcalidrawWithOptions("designs/bitly", arcagent.ExcalidrawRenderOptions{Theme: "dark"})
err := arcagent.RenderExcalidrawSVG("designs/bitly", arcagent.ExcalidrawImageRenderOptions{Theme: "dark"})
err := arcagent.RenderExcalidrawPNG("designs/bitly", arcagent.ExcalidrawImageRenderOptions{Theme: "dark"})
```

Use `ValidateWorkspaceSources` before rendering or regeneration when rendered
files should not participate in validation.

Validation failures preserve the stable `status`, `artifact`, `rule`, and
`message` fields and also include actionable diagnostics where available:
`path` for the artifact file, `field` for the schema or reference location,
`expected` for the expected shape or known-reference set, and `hint` for a
concrete repair action.
