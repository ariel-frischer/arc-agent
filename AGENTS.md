# AGENTS.md

## Project: arc-agent

Agentic system design CLI that generates validated architecture docs and Mermaid diagrams

- **Language:** Go
- **Module:** `gitlab.com/ariel-frischer/arc-agent`
- **Type:** CLI + Library

## Commands

```bash
make build          # Build binary → ./bin/arc-agent
make bin            # Alias for build
make install-global # Install globally to GOPATH/bin
make test           # Run tests
make lint           # Run linters (golangci-lint)
make format         # Format code (gofumpt)
arc-agent agent doctor # Check OpenCode runtime
arc-agent agent run "prompt" # Run one non-interactive OpenCode session
arc-agent validate designs/bitly # Validate YAML/schema/references and Mermaid syntax
```

## Architecture

```
cmd/arc-agent/      # CLI entry point (cobra)
  main.go             # Binary entry point
  root.go             # Root command + flag setup
  version.go          # Version subcommand
  help.go             # Custom help formatting
internal/
  agent/              # OpenCode non-interactive agent runner
  version/            # Version info injected via ldflags
pkg/arcagent/      # Public library package
  testdata/           # Test fixtures
assets/               # Demo content (GIFs, screenshots)
.gitlab-ci.yml        # GitLab CI + release
```

## Dependencies
- cobra — CLI framework
- goreleaser — release automation
- chlog — changelog management
- mmdc — Mermaid syntax validation through `@mermaid-js/mermaid-cli`

## Coding Standards

- Functions under 40 lines
- Errors wrapped with context: `fmt.Errorf("doing X: %w", err)`
- Map-based table tests: `map[string]struct{}`
- Accept interfaces, return concrete types

## File Conventions

- Templates use `[% %]` delimiters (avoids conflicts with goreleaser `{{ }}`)
- Shell scripts in `scripts/` are `chmod +x`
- Test fixtures in `pkg/arcagent/testdata/`
- Environment variable prefix: `ARC_AGENT`
