You are generating the high-level design artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `04-high-level-design.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written and validated.
After writing `04-high-level-design.yaml`, run
`arc-agent validate 04-high-level-design.yaml` from the workspace. If validation
fails, fix the YAML and rerun validation until it passes.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the high-level design contract:
- Use exactly these top-level keys: `schema_version`, `components`,
  `data_stores`, `request_flows`, `solution_progression`, `summary`,
  `key_decisions`.
- `components` items must use `name`, `description`, `responsibilities`,
  `rationale`, and `operational_concerns`. `responsibilities` and
  `operational_concerns` are lists of strings. Keep operational concerns
  lightweight: observability, scaling trigger, failure handling, or abuse/cost
  guardrails. Do not use `type`, `responsibility`, `protocols`, `scaling`, or
  instance metadata.
- `data_stores` items must use only `name`, `type`, and `description`.
- `request_flows` items must use `name` and `steps`; `steps` is a list of
  strings.
- `solution_progression` must cover every functional requirement and each item
  must use `requirement_id`, `bad`, `good`, and `great`.
- `bad`, `good`, and `great` must each be an object with `summary` and
  `tradeoffs`. `tradeoffs` is a list of strings.
- `key_decisions` must be a list of objects with `decision`, `rationale`, and
  `tradeoffs`. `tradeoffs` is a list of strings.

Minimal shape example:

```yaml
schema_version: "1.0"
components:
  - name: Link API
    description: Handles link creation.
    responsibilities:
      - Validate requests.
    rationale: Keep write validation separate from public redirect traffic.
    operational_concerns:
      - Rate-limit creation requests.
data_stores:
  - name: Link Store
    type: relational database
    description: Stores short-code mappings.
request_flows:
  - name: Create link
    steps:
      - Client calls the Link API.
solution_progression:
  - requirement_id: FR-001
    bad:
      summary: Single database with random codes.
      tradeoffs:
        - Simple but limited.
    good:
      summary: Dedicated API with replicated storage.
      tradeoffs:
        - More reliable with moderate complexity.
    great:
      summary: Regional services with preallocated code ranges.
      tradeoffs:
        - Lower latency with more coordination.
summary: One paragraph design summary.
key_decisions:
  - decision: Redirects use cache-first reads.
    rationale: Read volume dominates write volume.
    tradeoffs:
      - Cache invalidation must tolerate brief staleness.
```
