#!/usr/bin/env bash
#
# Brings the next percona/pmm release into a sync/<tag> branch and runs the prune
# script. It never pushes and never opens a pull request; the upstream-sync workflow
# (or you) does that.
#
# main shares no history with percona/pmm. The `upstream` branch holds one snapshot
# commit per release, whose tree is exactly the release tag's tree, and main merges
# those snapshots. This script creates the next snapshot commit (not yet pushed) and
# merges it into a branch off main.
#
#   scripts/upstream-sync.sh
#
# Environment:
#   UPSTREAM_URL     default https://github.com/percona/pmm.git
#   SNAPSHOT_REF     default origin/upstream (the branch of snapshot commits)
#   BASE_BRANCH      default origin/main (the branch the sync branch starts from)
#   GITHUB_OUTPUT    if set, writes status=<up-to-date|ready|conflict>, branch, tag, snapshot
#
# Exit codes: 0 up to date or ready, 2 conflicts that need a person, 1 anything else.
# A conflict leaves the merge in progress on the sync branch so you can resolve it;
# rerere is enabled, so a resolution you record once is reused on the next sync.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

UPSTREAM_URL=${UPSTREAM_URL:-https://github.com/percona/pmm.git}
SNAPSHOT_REF=${SNAPSHOT_REF:-origin/upstream}
BASE_BRANCH=${BASE_BRANCH:-origin/main}

out() { [ -z "${GITHUB_OUTPUT:-}" ] || echo "$1" >> "$GITHUB_OUTPUT"; }

git config rerere.enabled true
git config rerere.autoupdate true
git config user.name  >/dev/null || git config user.name  "pfw-upstream-sync"
git config user.email >/dev/null || git config user.email "pfw-upstream-sync@users.noreply.github.com"

tip_subject=$(git log -1 --format=%s "$SNAPSHOT_REF")
tip_tag=$(sed -n 's/^Import percona\/pmm \(v[0-9][0-9.]*\) (upstream snapshot)$/\1/p' <<<"$tip_subject")
if [ -z "$tip_tag" ]; then
  echo "Tip of $SNAPSHOT_REF is not a snapshot commit: $tip_subject" >&2
  exit 1
fi

if git merge-base --is-ancestor "$SNAPSHOT_REF" "$BASE_BRANCH"; then
  tag=$(git ls-remote --tags --refs "$UPSTREAM_URL" 'v*' |
    sed 's|.*refs/tags/||' | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' |
    sort -V | awk -v cur="$tip_tag" 'found{print; exit} $0==cur{found=1}')
  if [ -z "$tag" ]; then
    echo "Already up to date: $tip_tag is merged and upstream has no newer release."
    out "status=up-to-date"
    exit 0
  fi
  git fetch --quiet --depth 1 "$UPSTREAM_URL" "refs/tags/$tag:refs/tags/upstream-$tag"
  snapshot=$(git commit-tree "upstream-$tag^{tree}" -p "$SNAPSHOT_REF" \
    -m "Import percona/pmm $tag (upstream snapshot)")
else
  # The tip snapshot was pushed but never merged into main (its pull request was closed).
  tag=$tip_tag
  snapshot=$(git rev-parse "$SNAPSHOT_REF")
fi

sync_branch=sync/$tag
echo "Merging percona/pmm $tag ($snapshot) into $sync_branch."
git checkout -B "$sync_branch" "$BASE_BRANCH"
out "branch=$sync_branch"
out "tag=$tag"
out "snapshot=$snapshot"

if ! git merge --no-ff --no-edit -m "Merge upstream percona/pmm $tag (PostgreSQL only)" "$snapshot"; then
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
echo "Ready: $sync_branch is $(git rev-list --count "$BASE_BRANCH..HEAD") commit(s) ahead of $BASE_BRANCH."
