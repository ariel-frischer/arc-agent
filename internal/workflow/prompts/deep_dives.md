You are generating the deep-dives artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `05-deep-dives.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written and validated.
After writing `05-deep-dives.yaml`, run `arc-agent validate 05-deep-dives.yaml`
from the workspace. If validation fails, fix the YAML and rerun validation
until it passes.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the deep-dives contract:
- Use exactly these top-level keys: `schema_version`, `deep_dives`, `review`.
- Include 2-3 `deep_dives`.
- Each deep dive item must use `id`, `title`, `addresses`, `summary`, `risks`,
  and `mitigations`.
- `addresses` must be a list of strings containing known FR-* or NFR-* IDs, not
  objects.
- Every `addresses` value must appear exactly in prior requirements as an
  `FR-*` or `NFR-*` ID. Do not use `CAP_choice`, bottleneck names, categories,
  or free-form labels in `addresses`.
- `risks` and `mitigations` must be lists of strings.
- Choose topics from scaling bottlenecks, latency targets, failure modes,
  consistency concerns, cost control, or security/compliance concerns.
- `review` must be a concise wrap section with `risks`, `gaps`, and
  `assumptions`. Each is a list of strings. Use it for the most important
  unresolved review notes, not for every component.

Minimal shape example:

```yaml
schema_version: "1.0"
deep_dives:
  - id: DD-001
    title: Redirect latency
    addresses:
      - NFR-001
      - FR-002
    summary: Keep redirects fast with regional caches.
    risks:
      - Cold cache misses can exceed the latency target.
    mitigations:
      - Warm hot mappings asynchronously.
review:
  risks:
    - Cold regional caches can miss the redirect latency target.
  gaps:
    - Abuse prevention policy needs product input.
  assumptions:
    - Short-code reads are much more frequent than writes.
```
