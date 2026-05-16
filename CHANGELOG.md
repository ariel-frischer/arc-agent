# Changelog

All notable changes to arc-agent will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Removed

- Obsolete workflow buildout design note.

### Fixed

- Align dark Excalidraw image exports with excalidraw_theme by using the resolved dark canvas background instead of excalirender dark-mode inversion.

## [0.1.0] - 2026-05-16

### Added

- OpenCode non-interactive agent runner defaults to opencode/minimax-m2.5-free.
- Workflow buildout roadmap for staged system design generation.
- Workflow commands for generating, validating, rendering, repairing, and resuming staged design artifacts.
- Deterministic Markdown and Mermaid outputs from validated workflow YAML artifacts.
- Prompt and repair-contract hardening from a real Bitly-style OpenCode MVP run.
- Makefile aliases for local bin builds and global installation
- Optional deep-dives workflow stage via --deep-dives
- Color-coded workflow stage dividers, completion status, and final summary output while arc-agent new runs
- Final workflow run summary showing workspace path, generated files, stage count, retries, and repair-triggering validation errors
- Public usage, artifact contract, and internal developer documentation under docs/
- Configurable Mermaid validation opt-out for arc-agent validate via --no-mermaid while keeping strict defaults.
- Config file path can now be overridden with --config or ARC_AGENT_CONFIG.
- OpenCode executable can be overridden with agent_command or ARC_AGENT_COMMAND.
- agent run now honors workdir and timeout defaults from config or environment.
- Config-backed defaults for workflow timeout, repair attempts, deep dives, and generated workspace output directory.
- Configurable repair_model and --repair-model for validation repair attempts, defaulting to the generation model when unset.
- Quiet workflow runs can now use arc-agent new --quiet as an alias for --agent-output=false.
- Machine-readable --json output for validate reports, render outcomes, and new --dry-run plans.
- Diagram artifacts now require a title and bounded description, render Mermaid title frontmatter, and show centered diagram metadata in DESIGN.md.
- Design artifacts now capture structured tradeoffs, component rationale, operational concerns, review risks/gaps/assumptions, and diagram intent constraints.
- Optional render outputs for diagram.svg, diagram.png, and diagram.excalidraw, with configurable default render formats.
- Dark-theme Excalidraw rendering via excalidraw_theme config and --excalidraw-theme.
- Configurable OpenCode permission profiles and scoped access controls for arc-agent new.
- Optional excalirender-backed image exports for diagram.excalidraw.svg and diagram.excalidraw.png.
- Opt-in new_render_excalidraw config and arc-agent new --render-excalidraw flag for automatic diagram.excalidraw and diagram.excalidraw.png output.
- Add GitLab CI quality gates for tests, lint, build, and GoReleaser snapshot dry-run.
- agent doctor now reports Mermaid and Excalidraw render dependency availability, versions when available, supported formats, and install hints.
- Repeatable benchmark scorecard command and Make target for fixed system-design outputs
- Workspace inspect/status command that summarizes manifest stages, validation failures, rendered outputs, resume point, and next action.
- Provider-based CLI agent runtime for OpenCode, Codex, and Claude Code with selectable --agent support.
- Codex runs now default to compact parsed JSONL output with configurable full-output opt-out.
- Deterministic Hello Interview reference cards now enrich stage prompts with relevant design patterns without requiring agent-side search or skill invocation.
- Stage prompts now include stronger per-stage quality guidance for requirements, entities, APIs, high-level design, deep dives, and diagrams.
- Direct structured-output workflow runner for arc-agent new via --runner direct and --direct, using OpenCode Go JSON schema responses and canonical YAML artifact writes.
- arc-agent new now prints total elapsed time in successful run summaries and on failure output.
- Workflow runs now print per-attempt TRY/RETRY lines and write attempt timing, retry, and direct request metadata into stage logs.
- Direct OpenCode Go runs can now persist a pasted API key to ~/.config/arc-agent/secrets.yaml and reuse it when env/.env keys are absent.
- Agent Skills SKILL.md with arc-agent workflow, validation, rendering, runner, and config guidance.
- GitHub-style curl installer and npx skills install commands for the future public arc-agent mirror.
- Direct mode documentation covering supported OpenCode Go models, auth behavior, and Codex/Claude structured-output research.
- Add top-level arc-agent init for first-run runner/provider setup, OpenCode Go key capture, color-coded checks, and recommended defaults.
- Interactive arc-agent init now uses TTY keyboard selectors and supports fully non-interactive direct setup via --opencode-go-api-key.
- arc-agent init now offers curated model selectors by runner and provider, including direct OpenCode Go, OpenCode CLI, Codex, Claude, and a custom model entry.
- GitHub Actions CI and release workflows for private GitHub release publishing.

### Fixed

- OpenCode command construction now matches the current CLI by removing the unsupported quiet flag.
- Validate Mermaid syntax with mmdc and require diagram agents to fix parse errors before completion
- Mermaid SVG output now uses native text labels for better viewer compatibility
- Workspace validation accepts default designs without deep dives
- Suppressed irrelevant usage output for workflow validation failures and added failing stage/artifact context to errors.
- Diagram prompts now require explicit high-contrast Mermaid text colors for filled nodes.
- Rendered DESIGN.md now inserts blank lines between adjacent sections and list groups for readable generated Markdown.
- Keep Excalidraw diagram titles centered over compact graph bounds so cyclic diagrams do not export with huge empty canvases.
- Preserve Mermaid queue/asymmetric nodes in SVG-backed Excalidraw rendering.
- Skip optional Mermaid layout tests when generated design fixtures are absent.
- Codex workflow runs now use an absolute generated workspace path so relative --out directories do not make codex exec fail before writing stage artifacts.
- Agent run tests now parse isolated command flag sets to avoid stale flag state across cases.
- Direct runner now uses OpenCode Go raw model ids such as kimi-k2.6 and normalizes opencode-go/ prefixes before API requests.
- Direct runner empty or length-capped responses now retry with the existing repair budget instead of failing the stage immediately.
- Direct runner HTTP client timeouts now fail after the timed-out attempt instead of silently spending the full retry budget.
- Agentic CLI runs now default to workspace-only project context and expose agent_context_scope/--agent-context-scope to opt into caller repo context.
- Provider runs now set PWD to the normalized workspace directory so OpenCode resolves the generated workspace as cwd instead of inheriting the caller repository root.
- OpenCode workspace-scoped runs now execute from an isolated temporary copy of the design workspace and copy only the generated artifact back, preventing parent repo and sibling design discovery.
- Collapse repeated same-direction Mermaid edges into one Excalidraw connector with merged labels.
- Claude workspace-sandbox runs now suppress user settings, global MCP discovery, slash commands, and broad tool exposure while keeping artifact generation functional.
- Workspace-isolated agent runs now expose a local arc-agent validator on PATH so providers can validate artifacts without reading the caller repository.
- Direct init setup no longer prompts for an agent provider when the direct runner is selected.
- arc-agent init TTY selectors now use raw terminal mode and render multiline choices with a selected-item indicator, preventing arrow escape sequences from echoing.
- arc-agent init selector rendering now uses raw-terminal-safe CRLF alignment, explains each choice for first-time users, shows the version banner, and handles Ctrl+C interrupts.
- arc-agent init selectors now follow autospec-style raw prompt conventions with fallback on raw-mode failure, clear-line redraws, visible key help, and Ctrl+D cancellation.
- arc-agent init selector descriptions now stay on single autospec-style rows to avoid terminal wrapping and duplicated labels during redraws.
- arc-agent init selectors now accept Enter immediately in raw mode and keep the terminal cursor on the selected indicator during navigation.
- arc-agent init selectors now move the cursor below the menu before continuing to the next prompt, preventing overlap after selection.
- arc-agent new now prints the workspace path before the initial resume decision.
- agent run --agent now ignores stale configured provider commands and models so switching to Codex or Claude does not inherit OpenCode init defaults.
- arc-agent init now restores terminal mode before prompting for a custom model, so typed custom input and Ctrl+C work normally.
- arc-agent init custom model entry now restores terminal mode before typed input and lets Escape return to the model selector.

### Changed

- Clarified arc-agent positioning as software engineering system design
- Workflow stage dividers now include an inline arc-agent marker.
- Increase the default per-stage OpenCode step budget from 8 to 50.
- Increase the default validation repair attempts from 1 to 2.
- Document excalirender installation and config-driven Excalidraw PNG/SVG auto-export.
- Improved Mermaid-to-Excalidraw connector routing with offset multi-edge paths and route-based labels for denser diagrams.
- Use Mermaid CLI SVG geometry when available to produce cleaner Excalidraw layouts, with the pure-Go converter retained as fallback.
- Keep default test runs fast by using fake Mermaid CLI binaries and making real mmdc SVG-layout checks opt-in with ARC_AGENT_EXTERNAL_TESTS=1.
- Update GoReleaser archive settings for v2 check compatibility.
- Split artifact schema structs into focused files.
- Added prompt contract regression tests for workflow stage and repair prompts.
- Validation reports now include artifact path, field, expected shape, and repair hint diagnostics for schema and cross-reference failures.
- Add fake-agent golden integration coverage for arc-agent new workflow runs.
- Document empirical Codex --output-schema behavior for one-turn generation, agentic inspection runs, and strict schema constraints.
- Clarify that Codex subscription auth supports structured output through Codex CLI workflows, not raw OpenAI API structured-output calls.
- Workflow manifests and dry-run output now record provider command metadata.
- Release automation now validates changelog sync, semver tags, quality gates, and GoReleaser dry-runs before tag publishing.
- Document arc-agent's staged YAML workflow advantages in the README.
- Add the CLI ASCII banner to the README.
- Clarify workflow prompt templates with arc-agent context, source-material boundaries, examples, and self-checks.
- Claude-backed arc-agent new workflows now default to full agent permissions so non-interactive Claude Code runs can write artifacts.
- Prompt rendering now includes explicit operating rules for instruction priority, source hierarchy, conflict handling, and private reasoning.
- Stage and repair prompts now clarify context usage and success criteria while preserving validated artifact contracts.
- Direct runner requests now use a longer default HTTP timeout for large structured-output stages.
- Successful workflow summaries now use an uppercase SUMMARY header.
- Restructure README to match the base-cli install, quickstart, features, usage, skill, and development flow.
- Keep README prerequisites concise and move detailed per-tool use cases to the usage guide.
- Agent CLI workflows now default to permissive workspace-scoped runs: provider sessions execute from isolated --out workspace copies, Codex keeps workspace-write sandbox with non-interactive/network config, OpenCode denies external directories, and Claude bypass mode is used only inside the isolated workspace.
- Claude provider runs now pass per-run sandbox settings for workspace-scoped non-interactive execution, aligning arc-agent's Claude automation with Claude Code's settings-based sandbox model.
- Diagram prompts now rely on the parent arc-agent process for Mermaid validation/rendering instead of asking providers to install or discover mmdc inside the sandbox.
- Expanded the README docs index with sandboxing, cookbook, benchmark, skills comparison, and stage flexibility references.
- Make arc-agent new default to auto runner selection, preferring schema-first OpenCode Go direct mode when a supported model and API key are available, with --agentic for explicit provider CLI fallback.
- Add arc-agent config set/get/toggle/keys commands, including opencode_go_api_key secret storage for direct mode setup.
- Direct OpenCode Go defaults now use explicit opencode-go/kimi-k2.6 model ids in config and CLI output while preserving API request normalization.
- arc-agent init Ready output now prints the copyable example command on its own line.
- Long arc-agent new prompts now default to concise workspace slugs with deterministic hash suffixes.
- Release automation now targets GitHub releases with GoReleaser while still pushing tags to the existing origin remote.

## [0.0.1] - 2026-01-01

### Added

- Initial project scaffolding

[Unreleased]: https://github.com/ariel-frischer/arc-agent/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/ariel-frischer/arc-agent/compare/v0.0.1...v0.1.0
