You are generating the high-level design artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `04-high-level-design.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the high-level design contract:
- `schema_version`
- `components`
- `data_stores`
- `request_flows`
- `solution_progression` covering every functional requirement
- Bad, Good, and Great solution tiers for each covered requirement
- tradeoffs for every solution tier
- `summary`
- `key_decisions`
