#!/usr/bin/env bash
#
# Merges upstream Percona PMM (percona/pmm main) into a new sync/<date> branch and
# runs the prune script. It never pushes and never opens a pull request; the
# upstream-sync workflow (or you) does that.
#
#   scripts/upstream-sync.sh            merge, prune, commit
#
# Environment:
#   UPSTREAM_URL     default https://github.com/percona/pmm.git
#   UPSTREAM_BRANCH  default main
#   BASE_BRANCH      default main (the branch the sync branch starts from)
#   SYNC_BRANCH      default sync/<UTC date>
#   GITHUB_OUTPUT    if set, writes status=<up-to-date|ready|conflict>, branch=<name>
#
# Exit codes: 0 up to date or ready, 2 conflicts that need a person, 1 anything else.
# A conflict leaves the merge in progress on the sync branch so you can resolve it;
# rerere is enabled, so a resolution you record once is reused on the next sync.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

UPSTREAM_URL=${UPSTREAM_URL:-https://github.com/percona/pmm.git}
UPSTREAM_BRANCH=${UPSTREAM_BRANCH:-main}
BASE_BRANCH=${BASE_BRANCH:-main}
SYNC_BRANCH=${SYNC_BRANCH:-sync/$(date -u +%Y-%m-%d)}

out() { [ -z "${GITHUB_OUTPUT:-}" ] || echo "$1" >> "$GITHUB_OUTPUT"; }

git config rerere.enabled true
git config rerere.autoupdate true
git config user.name  >/dev/null || git config user.name  "pfw-upstream-sync"
git config user.email >/dev/null || git config user.email "pfw-upstream-sync@users.noreply.github.com"

if git remote get-url upstream >/dev/null 2>&1; then
  git remote set-url upstream "$UPSTREAM_URL"
else
  git remote add upstream "$UPSTREAM_URL"
fi
git fetch --quiet upstream "$UPSTREAM_BRANCH"
UP=$(git rev-parse FETCH_HEAD)

if ! git merge-base "$BASE_BRANCH" "$UP" >/dev/null 2>&1; then
  echo "No common ancestor between $BASE_BRANCH and upstream $UPSTREAM_BRANCH." >&2
  echo "The history link commit for pfm 2031dd7 (the seed) is missing from $BASE_BRANCH." >&2
  exit 1
fi

if git merge-base --is-ancestor "$UP" "$BASE_BRANCH"; then
  echo "Already up to date with upstream ($UP)."
  out "status=up-to-date"
  exit 0
fi

echo "Upstream has $(git rev-list --count "$BASE_BRANCH..$UP") new commit(s); merging into $SYNC_BRANCH."
git checkout -B "$SYNC_BRANCH" "$BASE_BRANCH"
out "branch=$SYNC_BRANCH"

if ! git merge --no-ff --no-edit -m "Merge upstream $UPSTREAM_BRANCH ($(git rev-parse --short "$UP")) into $SYNC_BRANCH" "$UP"; then
  # Files we pruned and upstream changed: keep them deleted. The prune script would
  # remove them anyway; do it here so only real conflicts are left.
  while IFS= read -r f; do
    git rm --quiet -- "$f"
  done < <(git diff --name-only --diff-filter=U | while read -r p; do
    # "deleted by us": no stage-2 entry
    git ls-files -u -- "$p" | awk '$3==2{f=1} END{if(!f) print "'"$p"'"}' | head -1
  done | sort -u | grep -v '^$' || true)

  if [ -n "$(git diff --name-only --diff-filter=U)" ]; then
    echo "Conflicts that need a person:" >&2
    git diff --name-only --diff-filter=U >&2
    out "status=conflict"
    exit 2
  fi
  git -c core.editor=true merge --continue
fi

scripts/prune-non-postgres.sh
if [ -n "$(git status --porcelain)" ]; then
  git add -A
  git commit --quiet -m "chore(prune): re-apply the PostgreSQL-only prune after upstream sync"
fi

out "status=ready"
echo "Ready: $SYNC_BRANCH is $(git rev-list --count "$BASE_BRANCH..HEAD") commit(s) ahead of $BASE_BRANCH."
