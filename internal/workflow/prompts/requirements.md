You are generating the requirements artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `01-requirements.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the requirements contract:
- `schema_version`
- `problem`
- 3-5 `functional_requirements` with stable IDs like `FR-001`
- 3-5 `non_functional_requirements` with stable IDs like `NFR-001`
- explicit `cap_choice`
- numeric `latency_targets`
- `throughput`, `scalability`, and `durability`
- `out_of_scope`
- `assumptions`
