You are generating the diagram artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `06-diagram.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the diagram contract:
- Use exactly these top-level keys: `schema_version`, `mermaid`,
  `referenced_components`, and optional `notes`.
- `mermaid` is required and must be a YAML block scalar containing Mermaid
  syntax. Do not use `diagram`, ASCII art, `connections`, or prose diagrams.
- Prefer `flowchart LR` for a left-to-right primary flow.
- Use numbered labels matching functional requirements where useful.
- Mark async paths clearly.
- Include storage, cache, queue, CDN, or worker nodes where relevant.
- `referenced_components` must be a list of strings matching known high-level
  design component names from `04-high-level-design.yaml`. Do not include data
  stores, queues, caches, or Mermaid node labels unless they are also listed as
  high-level design components.

Minimal shape example:

```yaml
schema_version: "1.0"
mermaid: |
  flowchart LR
    User[User] -->|1 Create link| LinkAPI[Link API]
    Visitor[Visitor] -->|2 Resolve short URL| RedirectService[Redirect Service]
    RedirectService --> RedirectCache[(Redirect Cache)]
    RedirectService -->|async click event| ClickQueue[Click Event Queue]
referenced_components:
  - Link API
  - Redirect Service
notes:
  - Analytics are asynchronous to preserve redirect latency.
```
