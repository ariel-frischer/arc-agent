---
name: arc-agent
description: >
  Software engineering system design CLI that generates validated architecture docs and Mermaid diagrams
license: MIT
compatibility:
  - Claude Code
  - Cursor
  - Codex
  - Gemini CLI
  - VS Code
metadata:
  author: Ariel Frischer
  version: 0.0.1
  tags: go, cli, library
allowed-tools: Bash Read Write Edit
---

# arc-agent

Software engineering system design CLI that generates validated architecture docs and Mermaid diagrams

## Commands

```bash
arc-agent --help              # Show available commands
arc-agent new "prompt"        # Generate a validated design workspace
arc-agent validate <path>     # Validate YAML/schema/references and Mermaid syntax
arc-agent render <workspace>  # Render DESIGN.md and diagram.mmd
arc-agent agent doctor        # Check OpenCode runtime
arc-agent agent run "prompt"  # Run one non-interactive OpenCode session
arc-agent version             # Show version info
arc-agent completion bash     # Shell completion: bash|zsh|fish|powershell
```

Default runtime: `opencode run -m opencode/minimax-m2.5-free`.
Mermaid validation uses `mmdc` from `@mermaid-js/mermaid-cli`.

## Library Usage

```go
import "gitlab.com/ariel-frischer/arc-agent/pkg/arcagent"
```

## Project Structure

Includes: Makefile, CI pipelines, CHANGELOG.yaml + CHANGELOG.md, TODO.md, assets/ directory, .gitignore, LICENSE.
Test fixtures live in `pkg/arcagent/testdata/`.

## Development

```bash
make build          # Build binary
make bin            # Build binary at bin/arc-agent
make install-global # Install globally to GOPATH/bin
make test           # Run tests
make lint           # Run linters
make format         # Format code
```
