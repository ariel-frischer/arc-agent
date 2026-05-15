You are repairing one invalid arc-agent artifact.

Work non-interactively.
Use at most [% .MaxSteps %] agent steps.
Stage: [% .StageName %]
Write ONLY `[% .ArtifactPath %]`.
Do not proceed to another stage.
Do not generate markdown unless the requested artifact contract requires it.
Do not claim success unless the file was written and validated.
After writing `[% .ArtifactPath %]`, run
`arc-agent validate [% .ArtifactPath %]` from the workspace. If validation
fails, fix the artifact and rerun validation until it passes.

User prompt:
[% .UserPrompt %]

Expected artifact contract:
[% .ArtifactContract %]

Validation errors to fix:
[% .ValidationErrors %]

Prior validated YAML context:
[% .PriorContext %]
