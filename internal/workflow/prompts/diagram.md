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
- `schema_version`
- `mermaid` as a YAML block scalar
- left-to-right primary flow
- numbered labels matching functional requirements where useful
- async paths clearly marked
- storage, cache, queue, CDN, or worker nodes where relevant
- `referenced_components` matching known high-level design components
