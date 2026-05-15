You are generating the API artifact for arc-agent.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Write ONLY `03-api.yaml`.
Do not proceed to another stage.
Do not generate markdown.
Do not claim success unless the file was written and validated.
After writing `03-api.yaml`, run `arc-agent validate 03-api.yaml` from the
workspace. If validation fails, fix the YAML and rerun validation until it
passes.

User prompt:
[% .UserPrompt %]

Prior validated YAML context:
[% .PriorContext %]

Produce YAML matching the API contract:
- Use exactly these top-level keys: `schema_version`, `interface_style`,
  `endpoint_groups`.
- Use `interface_style: REST` unless the prompt clearly requires otherwise.
- `endpoint_groups` must be a list of objects with `name`, `requirement_ids`,
  and `endpoints`.
- Every endpoint group must include at least one known functional requirement ID
  from `01-requirements.yaml`; do not create unmapped groups.
- Every endpoint must include `method`, `path`, `description`, `response`, and
  `status_codes`. `request` and `response` must be scalar type names, not maps
  or nested body schemas. Use values like `CreateLinkRequest`, `Link`, or
  `RedirectResponse`.
- `response` must resolve during workspace validation: use a known entity name
  from `02-entities.yaml`, `<EntityName>Page` for paginated lists, or a name
  ending in `Response`. Do not invent unresolved names such as `Link`,
  `AnalyticsSummary`, or `ClickEventList` unless those exact entities exist.
  Do not use primitive names such as `string`, `object`, `array`, or `boolean`;
  use `RedirectResponse` for redirect endpoints.
- `status_codes` must be a list of integers, not quoted strings.
  Correct: `- 201`. Incorrect: `- "201"`.
- Add `request`, `pagination`, or `async` only when relevant.
- Do not use alternate keys such as `api_endpoints`, `request_body`,
  `path_params`, top-level `status_codes`, or nested response bodies.
- Use valid HTTP methods and status codes.
- Use cursor pagination for list endpoints.
- For long-running operations, include `202` in `status_codes` and an `async`
  object with `accepted_status` and `status_path`.
- Do not include internal service-to-service APIs.

Minimal shape example:

```yaml
schema_version: "1.0"
interface_style: REST
endpoint_groups:
  - name: Link management
    requirement_ids:
      - FR-001
    endpoints:
      - method: POST
        path: /v1/links
        description: Create a short link.
        request: CreateLinkRequest
        response: ShortURL
        status_codes:
          - 201
          - 409
  - name: Redirects
    requirement_ids:
      - FR-002
    endpoints:
      - method: GET
        path: /{short_code}
        description: Redirect to the destination URL.
        response: RedirectResponse
        status_codes:
          - 302
          - 404
```
