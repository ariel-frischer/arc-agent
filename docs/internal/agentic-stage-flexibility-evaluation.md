# Agentic Stage Flexibility Evaluation

Date evaluated: 2026-05-16

This note records a small empirical pass over the agentic `arc-agent new`
workflow. The goal was to understand what the optional deep-dives stage adds,
whether later stages revise earlier stage artifacts, and whether a final review
or critique/fix loop would likely improve generated designs.

Prompts were selected from `docs/system-design-command-cookbook.md`. Runs used
OpenCode in agentic mode, not the direct structured-output runner.

## Questions

1. What does the optional deep-dives stage do?
2. Do later stages edit or rearrange earlier stage files during agentic runs?
3. How many stages/retries does DeepSeek flash/pro take in practice?
4. Does `--deep-dives` materially improve final output?
5. Would a final review stage, critique stage, or fix stage improve designs?

## Source Behavior

The optional deep-dives stage inserts `05-deep-dives.yaml` between
`04-high-level-design.yaml` and `06-diagram.yaml`.

Conceptually, it is a risk-analysis stage. It reads the validated requirements,
entities, API, and high-level design, then writes 2-3 concrete deep dives tied to
known `FR-*` and `NFR-*` IDs. The prompt asks for bottlenecks, failure modes,
mitigations, operational signals, and unresolved review notes.

It is not designed to revise upstream artifacts. Stage prompts explicitly say to
write only the current artifact:

- `internal/workflow/prompts/deep_dives.md`: `Write ONLY 05-deep-dives.yaml`.
- `internal/workflow/prompts/diagram.md`: `Write ONLY 06-diagram.yaml`.

The orchestrator also runs stages in an isolated workspace and copies back only
the current stage artifact on success. That means even if an agent edits an
earlier file inside its temporary workspace, those edits are not accepted into
the real workspace unless the copied-back artifact is changed.

This explains the current source-of-truth feel: each completed stage becomes
fixed validated input for later stages.

## Run Summary

The first default/restricted flash runs were excluded from quality comparison.
They failed or timed out during the requirements stage because OpenCode reported
`edit`/`write` permission denials even for the intended artifact path. Later
full-permission runs completed cleanly. A concurrent sandboxing change landed
during the experiment; the paired ticketing runs were after that change and also
completed cleanly.

| Prompt | Model | Deep dives | Stages | Retries | Elapsed |
| --- | --- | --- | ---: | ---: | ---: |
| News feed | `opencode-go/deepseek-v4-flash` | yes | 6 | 0 | 8m38s |
| Ride hailing | `opencode-go/deepseek-v4-flash` | no | 5 | 0 | 8m19s |
| Spotify | `opencode-go/deepseek-v4-flash` | yes | 6 | 0 | 11m21s |
| Ticketing paired | `opencode-go/deepseek-v4-flash` | yes | 6 | 0 | 7m40s |
| Ticketing paired | `opencode-go/deepseek-v4-flash` | no | 5 | 0 | 7m10s |
| YouTube core video | `opencode-go/deepseek-v4-pro` | yes | 6 | 0 | 29m24s |
| File storage | `opencode-go/deepseek-v4-pro` | no | 5 | 0 | 24m47s |

Approximate observations:

- Flash completed valid full-permission designs in roughly 7-11 minutes.
- Pro completed valid designs in roughly 25-30 minutes.
- All successful full-permission samples completed with zero orchestrator-level
  retries.
- The extra deep-dives stage generally added one stage and roughly 30 seconds to
  2 minutes in flash runs, depending on prompt and stage complexity.
- HLD is usually the longest stage. Pro HLD took 10-12 minutes in the two pro
  samples.

OpenCode logs do not expose a clean canonical step count. A rough count of
visible tool/action lines varied widely by stage and model, but was not stable
enough to treat as a product metric.

## Cross-Artifact Editing

In successful runs, accepted write/edit actions targeted the current stage
artifact only. Examples:

- Requirements wrote `01-requirements.yaml`.
- Entities wrote `02-entities.yaml`.
- API wrote or edited `03-api.yaml`.
- HLD wrote or edited `04-high-level-design.yaml`.
- Deep dives wrote or edited `05-deep-dives.yaml`.
- Diagram wrote `06-diagram.yaml`; one run also wrote a temporary `.mmd` file
  for Mermaid validation.

No successful run showed later stages intentionally revising earlier source
artifacts as part of accepted output.

Some agents did read earlier artifacts and some used shell redirection to write
the current artifact when tool permissions were awkward. That is different from
changing the prior validated design.

## Deep-Dives Impact

The paired ticketing prompt was the cleanest deep-vs-no-deep comparison:

| Run | Elapsed | Final `DESIGN.md` lines | Notes |
| --- | ---: | ---: | --- |
| With deep dives | 7m40s | 250 | Added explicit risk sections on seat lock contention, virtual queue behavior, checkout idempotency, payment-seat reconciliation, and hold expiry races. |
| Without deep dives | 7m10s | 195 | Produced a valid and coherent design, but with less explicit failure probing and operational review depth. |

The no-deep ticketing design was already reasonable: it included seat inventory
locking, checkout idempotency, async reconciliation, sharding by event, and hold
expiry. The deep version did not fundamentally change the architecture. It made
the final design more reviewable by surfacing why the architecture could fail
and which signals would prove the design was working.

Across other deep samples, `05-deep-dives.yaml` was strongest when it focused on
specific pressure points:

- News feed: celebrity fanout, feed cache stampede, Kafka backlog.
- Spotify: search freshness, CDN playback cold starts, playlist reorder
  atomicity.
- YouTube: transcoding idempotency, CDN manifest staleness, object-storage event
  reconciliation.

These are useful interview-quality probes. The current stage mostly improves
risk analysis and final markdown richness, not upstream architectural
correction.

## Assessment

The current stage discipline is a good default. Letting every later stage freely
edit earlier artifacts would make resume behavior, validation, and artifact
provenance harder to reason about. A later stage may discover that an earlier
entity or requirement should change, but silently mutating upstream files would
also require invalidating every dependent artifact.

The current behavior has a clear invariant:

- Earlier validated artifacts are source material.
- The current stage writes exactly one artifact.
- The CLI validates that artifact before moving forward.

That invariant is worth preserving.

The gap is that the workflow lacks a first-class mechanism for controlled
upstream revision after the model gains more understanding. Deep dives identify
risks, but they do not apply design corrections.

## Recommendation

Add a final review/fix flow rather than loosening every stage boundary.

Recommended shape:

1. `review` stage reads all artifacts and emits structured findings.
2. Findings include severity, affected artifact, dependency impact, and proposed
   patch intent.
3. `fix` stage applies approved/schema-valid changes to specific artifacts.
4. If an upstream artifact changes, mark dependent stages stale and rerun them.

Example review schema shape:

```yaml
schema_version: "1.0"
findings:
  - id: REV-001
    severity: high
    artifact: 04-high-level-design.yaml
    issue: Seat hold source of truth is split between Redis and the relational inventory store.
    impact: Diagram and final DESIGN.md may describe inconsistent hold expiry semantics.
    recommendation: Make relational inventory the source of truth and use Redis only as a TTL acceleration layer.
    invalidates:
      - 05-deep-dives.yaml
      - 06-diagram.yaml
```

This gives the model a place to say "given later understanding, the design should
switch this around" without weakening the normal deterministic pipeline.

Potential implementation variants:

- **Lightweight:** Add `07-review.yaml` and render it into `DESIGN.md`; no
  automatic fixes. This is safest and likely useful immediately.
- **Controlled fix:** Add `arc-agent review --fix` that applies only
  schema-constrained changes and reruns dependent stages.
- **Interactive approval:** Generate review findings, require user approval for
  each fix, then rerun invalidated artifacts.

The most pragmatic next step is the lightweight `review` artifact. It would give
the final output a stronger critique loop without changing stage invalidation
semantics yet.

