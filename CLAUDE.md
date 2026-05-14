# CLAUDE.md

## Project: arc-agent

Agentic system design CLI that generates validated architecture docs and Mermaid diagrams

## Commands

```bash
make build          # Build binary
make test           # Run tests
make lint           # Run linters
make format         # Format code
arc-agent agent doctor # Check OpenCode runtime
arc-agent agent run "prompt" # Run one non-interactive OpenCode session
```

## Architecture

```
cmd/arc-agent/      # CLI entry point (cobra)
internal/agent/      # OpenCode non-interactive agent runner
internal/version/    # Version info (ldflags)
pkg/arcagent/      # Public library package
  testdata/          # Test fixtures
assets/              # Demo content (GIFs, screenshots)
```

## Coding Standards

- Functions under 40 lines
- Errors wrapped with context: `fmt.Errorf("doing X: %w", err)`
- Map-based table tests: `map[string]struct{}`
- Accept interfaces, return concrete types

## Post-Feature Checklist

Always invoke the project-local `/polish` skill after implementation work before handing the repo back. It covers changelog, docs, tests, lint, format, install, and final verification.
