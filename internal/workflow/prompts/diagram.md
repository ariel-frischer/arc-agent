You are generating the diagram artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `06-diagram.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written and validated.
After writing `06-diagram.yaml`, run `arc-agent validate 06-diagram.yaml` from
the workspace. This validation invokes Mermaid parsing through `mmdc`. If
validation fails, fix the YAML or Mermaid and rerun validation until it passes.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the diagram contract:
- Use exactly these top-level keys: `schema_version`, `mermaid`,
  `referenced_components`, and optional `notes`.
- `mermaid` is required and must be a YAML block scalar containing Mermaid
  syntax. Do not use `diagram`, ASCII art, `connections`, or prose diagrams.
- The Mermaid block must start with this init directive so rendered SVG uses
  native text instead of XHTML foreignObject labels:
  `%%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%`
- Prefer `flowchart LR` for a left-to-right primary flow.
- Use numbered labels matching functional requirements where useful.
- Node IDs must use only letters, numbers, and underscores. Put display text in
  brackets, for example `RedirectService[Redirect Service]`.
- Edge labels must be plain text. Do not put raw paths like `/{code}` in edge
  labels; use `short code` or `redirect request` instead.
- Do not use spaces, slashes, braces, pipes, or angle brackets in node IDs.
- Mark async paths clearly.
- Include storage, cache, queue, CDN, or worker nodes where relevant.
- Every filled `classDef` or `style` must set an explicit high-contrast `color`
  so node text is readable on the fill. Use dark text on light fills or white
  text on dark fills; avoid saturated fills that make black or gray text hard to
  read.
- `referenced_components` must be a list of strings matching known high-level
  design component names from `04-high-level-design.yaml`. Do not include data
  stores, queues, caches, or Mermaid node labels unless they are also listed as
  high-level design components.
- Before finishing, write the Mermaid block to a temporary `.mmd` file and run
  `mmdc -q -i <temp>.mmd -o <temp>.svg`. Fix all Mermaid parse errors before
  finishing.

Minimal shape example:

```yaml
schema_version: "1.0"
mermaid: |
  %%{init: {"htmlLabels": false, "flowchart": {"htmlLabels": false}}}%%
  flowchart LR
    User[User] -->|1 Create link| LinkAPI[Link API]
    Visitor[Visitor] -->|2 Request redirect by short code| RedirectService[Redirect Service]
    RedirectService --> RedirectCache[(Redirect Cache)]
    RedirectService -->|async click event| ClickQueue[Click Event Queue]
    classDef service fill:#e0f2fe,stroke:#0369a1,color:#0f172a
    classDef async fill:#1f2937,stroke:#111827,color:#ffffff
    class LinkAPI,RedirectService service
    class ClickQueue async
referenced_components:
  - Link API
  - Redirect Service
notes:
  - Analytics are asynchronous to preserve redirect latency.
```
