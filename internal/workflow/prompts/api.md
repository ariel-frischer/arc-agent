You are generating the API artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `03-api.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the API contract:
- `schema_version`
- `interface_style`, using REST unless the prompt clearly requires otherwise
- `endpoint_groups` mapped to functional requirement IDs
- valid HTTP methods and paths
- request and response shapes
- status codes
- cursor pagination for list endpoints
- `202` plus a status URL for long-running operations
- no internal service-to-service APIs
