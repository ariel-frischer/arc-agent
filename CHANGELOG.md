# Changelog

All notable changes to arc-agent will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.1.5] - 2026-05-16

### Fixed

- Codex-selected new workflows now stay on the agent runner with Codex defaults instead of falling into OpenCode Go direct/Kimi settings or configured OpenCode commands.
- Kimi direct requests now omit temperature, disable thinking explicitly, and keep max_tokens as the compatible output limit based on OpenCode Go smoke results.

### Changed

- Tighten system design prompts to encourage explicit correctness mechanisms, async handoff boundaries, protocol semantics, and flexible entity counts.
- Made direct Kimi thinking control configurable with disabled, enabled, and omit modes.
- Recorded disabled-thinking Kimi evaluation results and OpenCode Go caveats.
- Default enabled direct Kimi thinking to the provider minimum budget and reject invalid low budgets.
- Default enabled direct Kimi thinking to the 4096-token balanced budget based on scoring, while keeping 1024 as the minimum configurable budget.
- Documented OpenCode Go model compatibility probes and Kimi K2.6 thinking-budget scoring for direct mode.

## [0.1.4] - 2026-05-16

### Fixed

- Direct mode now retries HTTP timeouts and truncated JSON responses, honors the workflow timeout for direct requests, canonicalizes generated schema versions, and defaults new direct runs to four retry attempts.

## [0.1.3] - 2026-05-16

### Fixed

- Installer now reports PATH shadowing even when the target binary is already up to date.
- Version output now keeps the release tag prefix in GoReleaser builds and uses Go module version metadata for versioned Go installs when ldflags leave Version as dev.

## [0.1.2] - 2026-05-16

### Fixed

- GitHub release workflow now rewrites and verifies release bodies from chlog output after GoReleaser publishing.
- Installer now warns when another arc-agent binary appears earlier on PATH and prints direct commands for the newly installed release.

## [0.1.1] - 2026-05-16

### Removed

- Obsolete workflow buildout design note.

### Fixed

- Align dark Excalidraw image exports with excalidraw_theme by using the resolved dark canvas background instead of excalirender dark-mode inversion.

### Added

- Tracked examples gallery with validated design workspaces, Mermaid renders, and dark-theme Excalidraw renders.

### Changed

- Benchmark evaluator is now gated behind dev builds and documented only as experimental maintainer tooling.

## [0.1.0] - 2026-05-16

### Added

- Staged system-design workspace generation with validated YAML artifacts and deterministic Markdown/Mermaid rendering.
- Multi-runner support for OpenCode, Codex, Claude Code, and direct OpenCode Go structured-output generation.
- Resume, repair, dry-run, JSON output, and inspect/status workflows for generated design workspaces.
- Configurable rendering outputs for Mermaid, SVG/PNG, Excalidraw, and dark-theme exports.
- First-run initialization, config management, dependency diagnostics, install docs, and agent skill packaging.
- GitHub Actions CI/release workflows and GoReleaser packaging for private GitHub releases.

### Fixed

- Agent execution, workspace isolation, provider command handling, and validation handoff issues across OpenCode, Codex, and Claude Code.
- Mermaid validation/rendering, SVG/Excalidraw compatibility, dark diagram readability, and generated Markdown formatting issues.
- Direct runner retry, timeout, model normalization, API-key persistence, and terminal setup behavior.

### Changed

- Default generation now favors schema-first direct mode when configured, with safer workspace-scoped agent permissions.
- Prompt contracts, validation diagnostics, and Hello Interview reference context were hardened for more reliable design output.
- Release automation now validates changelog sync, quality gates, and GoReleaser dry-runs before publishing.

## [0.0.1] - 2026-01-01

### Added

- Initial project scaffolding

[Unreleased]: https://github.com/ariel-frischer/arc-agent/compare/v0.1.5...HEAD
[0.1.5]: https://github.com/ariel-frischer/arc-agent/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/ariel-frischer/arc-agent/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/ariel-frischer/arc-agent/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/ariel-frischer/arc-agent/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/ariel-frischer/arc-agent/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/ariel-frischer/arc-agent/compare/v0.0.1...v0.1.0
