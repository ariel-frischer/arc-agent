You are generating the requirements artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `01-requirements.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written and validated.
After writing `01-requirements.yaml`, run
`arc-agent validate 01-requirements.yaml` from the workspace. If validation
fails, fix the YAML and rerun validation until it passes.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the requirements contract:
- Use exactly these top-level keys:
  `schema_version`, `problem`, `functional_requirements`,
  `non_functional_requirements`, `cap_choice`, `latency_targets`, `throughput`,
  `scalability`, `durability`, `out_of_scope`, `assumptions`.
- `functional_requirements` must be a list of objects with only `id` and
  `description`. Use 3-5 stable IDs like `FR-001`.
- `non_functional_requirements` must be a list of objects with `id`,
  `category`, `description`, and `measurable_target`. Use 3-5 stable IDs like
  `NFR-001`.
- `cap_choice` must be an object, not a scalar string:
  `choice: AP for reads, CP for writes` and `rationale: ...`.
- `latency_targets` must be a list of objects with `operation` and `target`.
  Put numeric latency in `target`, such as `p95 under 100 ms`.
- `throughput`, `scalability`, and `durability` must be non-empty strings.
- `out_of_scope` and `assumptions` must be lists of strings.

Minimal shape example:

```yaml
schema_version: "1.0"
problem: One sentence problem statement.
functional_requirements:
  - id: FR-001
    description: Users can perform the primary action.
non_functional_requirements:
  - id: NFR-001
    category: latency
    description: The critical read path must be fast.
    measurable_target: p95 under 100 ms.
cap_choice:
  choice: AP for reads, CP for writes.
  rationale: Explain the availability and consistency tradeoff.
latency_targets:
  - operation: primary read
    target: p95 under 100 ms
throughput: 100 million reads per day.
scalability: Horizontally scale stateless services and caches.
durability: Persist critical records in replicated storage.
out_of_scope:
  - Billing
assumptions:
  - Analytics can be eventually consistent.
```
