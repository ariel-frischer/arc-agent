You are generating the entities artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `02-entities.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written and validated.
After writing `02-entities.yaml`, run `arc-agent validate 02-entities.yaml`
from the workspace. If validation fails, fix the YAML and rerun validation
until it passes.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the entities contract:
- `schema_version`
- 3-6 `entities`
- include `User` unless explicitly out of scope
- each entity has `name`, `description`, `id_field`, and focused `fields`
- use one consistent ID style across entities
- do not produce a full database schema
