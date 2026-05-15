You are repairing one invalid arc-agent artifact.

arc-agent is a Go CLI and library that turns an agentic system-design workflow
into validated YAML artifacts and Mermaid diagrams.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Stage: [% .StageName %]
Write ONLY `[% .ArtifactPath %]`.
Do not proceed to another stage.
Do not generate markdown unless the requested artifact contract requires it.
Do not claim success unless the file was written and validated.
Think through the repair privately; write only the corrected artifact.
[% .ValidationInstruction %]

User prompt:
[% .UserPrompt %]

Expected artifact contract:
[% .ArtifactContract %]

Validation errors to fix:
[% .ValidationErrors %]

Prior validated YAML context:
[% .PriorContext %]

Treat validation errors as authoritative. Make the smallest repair that satisfies
the expected artifact contract, preserves valid existing content where possible,
and does not introduce extra top-level keys or unrelated redesigns.
Use prior context only to preserve valid names, IDs, and references. Do not use
repair as an opportunity to improve style, switch architecture patterns, or
expand scope beyond the validation failure.
Before finishing, privately check that the repaired artifact fixes every listed
validation error and still obeys the expected artifact contract.
