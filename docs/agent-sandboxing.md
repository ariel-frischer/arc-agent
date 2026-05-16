# Agent Sandboxing

`arc-agent new` runs provider CLIs against generated design workspaces. The
default goal is permissive execution inside the selected `--out` workspace, with
no useful visibility into sibling design directories or the caller repository.

The default context scope is `workspace`:

```bash
arc-agent new "Design chat" --out designs/out1
```

In that mode, each provider run uses an isolated temporary copy of
`designs/out1`. The agent sees the root files already present in that workspace,
writes the current stage artifact, and `arc-agent` copies only that expected
artifact back to the real `--out` directory after a successful provider run.

## Provider Support

| Provider | Native sandbox support | `arc-agent` behavior |
|---|---|---|
| OpenCode | Permission rules, not a hard OS sandbox | Runs with `--dir <isolated-out-dir>` and injects per-run `OPENCODE_CONFIG_CONTENT`. External directories are denied, and read/list/grep/edit rules are scoped to the isolated workspace. |
| Codex | Native CLI sandbox | Runs with `-C <isolated-out-dir> --sandbox workspace-write --skip-git-repo-check --ephemeral`. `arc-agent` also sets non-interactive approval config and enables sandbox network access only when web access is allowed. |
| Claude Code | OS-level sandbox for Bash commands plus permission modes | Runs from the isolated workspace copy with `--permission-mode bypassPermissions`, per-run `--settings` JSON that enables Claude sandboxing, `--setting-sources project,local`, strict empty MCP config, disabled slash commands, a small built-in tool list, and `--no-session-persistence`. Bash subprocesses are OS-sandboxed; built-in Read/Edit/Write tools still use Claude's permission system, so temp workspace isolation keeps sibling design directories absent from normal discovery. |

## Permission Profiles

`agent_permissions` controls bash/web permissiveness and provider-level
permission mapping:

| Profile | Default behavior |
|---|---|
| `restricted` | Read the generated workspace, write only the current stage artifact, deny bash, deny web. |
| `workspace` | Read/write the generated workspace, ask before bash, deny web. |
| `full` | Allow bash and web. In workspace context, file access is still clamped to the isolated `--out` copy. |

`arc-agent new` defaults to `full` because providers often need more autonomy
than a minimal policy allows. The workspace isolation is the boundary that keeps
that autonomy focused on the active design output.

## Context Scope

The default is:

```yaml
agent_context_scope: workspace
```

Use this for normal design generation. It prevents VCS/project discovery above
the generated workspace and enables the temp-workspace isolation path.

The escape hatch is:

```bash
arc-agent new "Design chat" --out designs/out1 --agent-context-scope cwd
```

`cwd` preserves caller repository context. In that mode, provider full-access
flags preserve their native meaning, and agents may inspect the caller repo and
nearby files according to the selected provider's own rules. Use it only when
the agent needs repo context beyond the generated design workspace.

## Why Temp Workspaces

The provider CLIs do not expose the same sandbox controls:

- Codex has a real `workspace-write` sandbox.
- OpenCode has granular permissions including `external_directory`, but those
  permissions are still tied to the process working directory.
- Claude Code has OS-level sandboxing for Bash subprocesses, configured through
  sandbox settings or the interactive `/sandbox` command. It does not expose a
  dedicated non-interactive `--sandbox` flag; `arc-agent` passes per-run
  `--settings` JSON to enable the same sandbox settings for `claude -p`.

The temp workspace gives all three providers the same practical boundary:
`--out` is the only useful filesystem context available during the stage run.
For Claude, this matters because the sandbox covers Bash subprocesses, while
Claude's built-in file tools are governed separately.

Each isolated workspace also gets a copy of the current `arc-agent` executable
at `<isolated-out-dir>/arc-agent`, and that directory is prepended to `PATH`.
This lets provider prompts run `arc-agent validate <artifact>` without granting
read access to the caller repository, GOPATH, or sibling design directories.
Agent prompts do not install Mermaid CLI or search outside the workspace for
rendering tools; after the stage artifact is copied back, the parent
`arc-agent` process performs deterministic Mermaid validation and rendering
from the host environment.

## Claude Requirements

Claude sandboxing requires host support:

- macOS: Seatbelt works out of the box.
- Linux and WSL2: install `bubblewrap` and `socat`.
- Ubuntu 24.04 and later may need an AppArmor profile for `bwrap`.
- WSL1 does not support Claude sandboxing.

`arc-agent` enables Claude sandboxing with `failIfUnavailable: true` for
workspace-scoped runs, so missing host dependencies fail explicitly instead of
silently running Bash commands without sandboxing.

The per-run Claude settings are equivalent to enabling `/sandbox` for the
non-interactive session:

```json
{
  "sandbox": {
    "enabled": true,
    "failIfUnavailable": true,
    "autoAllowBashIfSandboxed": true,
    "allowUnsandboxedCommands": false
  }
}
```

`arc-agent` also disables user setting sources and global MCP discovery for
workspace-scoped Claude runs. This prevents unrelated user hooks, MCP servers,
skills, and slash commands from appearing in the stage session.

## What Gets Copied Back

Only the current expected stage artifact is copied from the isolated workspace
back to the real `--out` directory. For example, during the requirements stage,
only `01-requirements.yaml` is copied back.

Generated logs, temporary files, or unrelated files created by the provider in
the isolated workspace are discarded with the temp directory.
