#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'USAGE'
Usage: scripts/release.sh <version>

Run local release preflight checks without tagging or publishing.

Arguments:
  <version>  Semver tag with a leading v, for example v0.1.0.

Checks:
  - clean git worktree, including staged and untracked files
  - changelog YAML validity and CHANGELOG.md sync
  - changelog release notes exist for the requested version
  - tag does not already exist locally or on origin
  - make test, make lint, make build
  - goreleaser check and snapshot dry-run with publish skipped
USAGE
}

fail() {
  echo "Error: $*" >&2
  exit 1
}

require_command() {
  local name="$1"
  local install_hint="$2"

  if ! command -v "${name}" >/dev/null 2>&1; then
    fail "${name} is required. ${install_hint}"
  fi
}

require_clean_tree() {
  if git diff --quiet && git diff --cached --quiet && [[ -z "$(git ls-files --others --exclude-standard)" ]]; then
    return
  fi

  echo "Error: working tree must be clean before release checks." >&2
  echo "Commit, remove, or intentionally ignore these files, then rerun prep-release:" >&2
  git status --short >&2
  exit 1
}

run_step() {
  local description="$1"
  shift

  echo "==> ${description}"
  "$@"
}

VERSION="${1:-}"
if [[ -z "${VERSION}" || "${VERSION}" == "-h" || "${VERSION}" == "--help" ]]; then
  usage
  [[ -n "${VERSION}" ]] && exit 0
  exit 1
fi

if [[ ! "${VERSION}" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$ ]]; then
  fail "VERSION must be a semver tag with a leading v, for example v0.1.0."
fi

BARE_VERSION="${VERSION#v}"
TAG="${VERSION}"

require_command chlog "Install chlog, then run: chlog validate && chlog check."
require_command goreleaser "Install GoReleaser v2, then rerun prep-release."

run_step "Checking git worktree is clean..." require_clean_tree

if git rev-parse -q --verify "refs/tags/${TAG}" >/dev/null; then
  fail "tag ${TAG} already exists locally. Pick a new version or delete the local tag intentionally."
fi

if git ls-remote --exit-code --tags origin "refs/tags/${TAG}" >/dev/null 2>&1; then
  fail "tag ${TAG} already exists on origin. Pick a new version."
fi

if git remote get-url github >/dev/null 2>&1 && git ls-remote --exit-code --tags github "refs/tags/${TAG}" >/dev/null 2>&1; then
  fail "tag ${TAG} already exists on github. Pick a new version."
fi

run_step "Validating CHANGELOG.yaml..." chlog validate
echo "==> Checking CHANGELOG.md is synced..."
if ! chlog check; then
  fail "CHANGELOG.md is stale or invalid. Run 'chlog sync', review the diff, commit it, then rerun prep-release."
fi

echo "==> Checking release notes for ${BARE_VERSION}..."
if ! chlog extract "${BARE_VERSION}" >/dev/null; then
  fail "CHANGELOG.yaml has no released ${BARE_VERSION} entry. Run 'chlog release ${BARE_VERSION}', then 'chlog sync', commit the changelog, and rerun prep-release."
fi

run_step "Running tests..." make test
run_step "Running lint..." make lint
run_step "Building local binary..." make build
run_step "Checking GoReleaser config..." goreleaser check
run_step "Running GoReleaser snapshot dry-run without publishing..." goreleaser release --snapshot --clean --skip=publish
run_step "Checking release checks left the worktree clean..." require_clean_tree

cat <<EOF

Release preflight passed for ${TAG}.

Next steps:
  1. Create and push the release tag:
     make release VERSION=${TAG}
  2. Watch the GitHub release workflow publish artifacts with GoReleaser.
EOF
