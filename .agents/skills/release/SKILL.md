---
name: release
description: "Prepare and execute an arc-agent release: preflight checks, changelog stamping, git tagging, GitHub CI, and GoReleaser publishing."
---

# Release Workflow

Use this workflow when releasing `arc-agent`.

## Preflight

Run these before tagging. Stop and fix any failure.

```bash
git status --short
make test
make lint
make build
chlog validate
chlog check
goreleaser check
```

## Version

Check current state:

```bash
git tag --sort=-v:refname | head -1
chlog show unreleased
```

For the first public/private GitHub release, use `v0.1.0` unless the changelog
or existing tags indicate a different version.

## Release Steps

### Stamp Changelog

```bash
chlog release 0.1.0
chlog sync
git add CHANGELOG.yaml CHANGELOG.md
git commit -m "release: v0.1.0"
```

### Local Release Preflight

```bash
make prep-release VERSION=v0.1.0
```

This verifies the clean worktree, changelog sync, release notes, duplicate tags,
tests, lint, local build, GoReleaser config, and a snapshot dry run.

### Tag and Push

```bash
make release VERSION=v0.1.0
```

`make release` creates the annotated tag and pushes it to `origin`. If a
`github` remote exists, push the same branch and tag there so GitHub Actions can
publish the GitHub release:

```bash
git push github HEAD:main
git push github v0.1.0
```

## GitHub Release

GitHub releases can be created in private repositories. The repo workflow uses
the repository-scoped `GITHUB_TOKEN`, runs tests, extracts release notes from
`CHANGELOG.yaml` with `chlog`, and publishes binaries through GoReleaser.

Watch the release workflow:

```bash
gh run list --branch main --limit 5
gh run watch
gh release view v0.1.0
```

## Dry Run

Use this before publishing when changing release config:

```bash
goreleaser release --snapshot --clean --skip=publish
```

## Return to Dev

After a release, keep `dev` synced with the released branch and land there for
the next work session.

```bash
git checkout dev
git merge main
git push origin dev
git push github dev
```
