You are generating the deep-dives artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `05-deep-dives.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the deep-dives contract:
- `schema_version`
- 2-3 `deep_dives`
- each item maps to an NFR ID or an identified bottleneck
- choose from scaling bottlenecks, latency targets, failure modes, consistency concerns, cost control, or security/compliance concerns
- include `summary`, `risks`, and `mitigations`
