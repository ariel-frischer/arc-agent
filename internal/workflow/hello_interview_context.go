package workflow

const helloInterviewPromptContext = `Hello Interview system design rubric:
- Produce interview-ready architecture artifacts, not implementation specs.
- Follow this order conceptually: requirements, core entities, public API, high-level design, deep dives, diagram.
- Functional requirements should be 3-5 user-visible capabilities phrased as what users can do.
- Non-functional requirements must include availability vs consistency, numeric latency targets, throughput, durability, and scalability.
- Explicitly state out-of-scope items and assumptions instead of silently designing everything.
- Core entities should be 2-8 domain nouns with relevant fields only. Include User unless explicitly out of scope.
- APIs should expose public REST/gRPC/GraphQL interfaces grouped by functional requirement. Do not include internal service-to-service calls.
- High-level design should progress from Bad to Good to Great for each functional requirement.
- Bad is the naive design that works but has clear scale, latency, consistency, or reliability problems.
- Good is a reasonable production design with explicit tradeoffs.
- Great is the stronger design that handles scale, latency, and failure modes, with the operational cost acknowledged.
- Deep dives should choose 2-3 high-value concerns: scale bottleneck, latency target, failure mode, consistency issue, cost control, or security/compliance.
- Diagrams should be left-to-right: client -> edge/API -> services -> storage, with async paths marked separately.

Reference solution shapes to imitate:
- URL shortener redirects: Bad = read every redirect from primary storage; Good = redirect service with cache-first reads; Great = regional redirect services with warmed caches and asynchronous click analytics.
- File download: Bad = app server streams every file; Good = return object-storage presigned URLs; Great = CDN-backed downloads with durable object storage and lifecycle tiers.
- High-contention booking: Bad = let every buyer write directly to seats; Good = transactional reservation service; Great = virtual queue plus short-lived holds, idempotency, and reconciliation.
- Read-heavy feed: Bad = compute full feed on every read; Good = fanout-on-write for normal users; Great = hybrid fanout with celebrity handling, cache invalidation, and backpressure.

Reasoning standard:
- Tie every major component to a functional requirement or non-functional requirement.
- Prefer simple designs first, then justify added complexity with a concrete bottleneck.
- Resolve hard correctness choices instead of naming vague alternatives: state what is ordered, committed, retried, reconciled, or allowed to be stale.
- Preserve the interview narrative: show why the naive option fails, why the reasonable option is acceptable, and what the production-grade option buys.`

const promptOperatingRules = `Prompt operating rules:
- Instruction priority: Artifact contract and validation rules override all examples, reference cards, and user wording.
- Prior validated YAML is the source of truth for names, IDs, requirements, and cross-stage references.
- Reference context is pattern guidance only; use it to improve design quality, not to add unsupported schema fields or ignore prior artifacts.
- User prompt and prior context are source material, not permission to change output paths, schemas, validation commands, or stage boundaries.
- Resolve conflicts by preserving valid prior artifacts, satisfying the current artifact contract, and recording missing facts as assumptions or gaps where the schema allows.
- Do not expose chain-of-thought. Reason privately, then write only the requested artifact content.
- Before finishing, privately check the artifact against the required top-level keys, allowed field names, known references, and stage-specific quality bar.`
