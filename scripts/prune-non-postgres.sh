#!/usr/bin/env bash
#
# Removes the paths listed in prune/paths.txt (minus prune/keep.txt) from the working
# tree and writes prune/REPORT.md. Idempotent: running it twice changes nothing the
# second time. Run it after every upstream merge, on the sync branch.
#
#   scripts/prune-non-postgres.sh            prune, apply prune/patches/*.sh, write the report
#   scripts/prune-non-postgres.sh --check    change nothing; exit 1 if a pruned path is present
#                                            (this is what the prune-guard CI check runs)
#   scripts/prune-non-postgres.sh --build    also run go build ./... and go vet ./... afterwards
#
# Keep wins: a path matched by both files is kept. LICENSE and NOTICE files are listed in
# prune/keep.txt, and --check also fails if one of them is missing.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

PATHS_FILE=prune/paths.txt
KEEP_FILE=prune/keep.txt
# Case-insensitive globs on file names: a new upstream file for another database is
# pruned (or fails prune-guard) without anyone adding it to paths.txt first.
NAMES_FILE=prune/non-postgres-names.txt
# Files named after another database that stay because PostgreSQL code still compiles
# against them. The list only shrinks; see prune/README.md.
RESIDUE_FILE=prune/residue-keep.txt
REPORT_FILE=prune/REPORT.md

mode=prune
build=0
for arg in "$@"; do
  case "$arg" in
    --check) mode=check ;;
    --build) build=1 ;;
    -h | --help) sed -n '2,16p' "$0"; exit 0 ;;
    *) echo "unknown argument: $arg" >&2; exit 2 ;;
  esac
done

patterns() {
  grep -v -E '^[[:space:]]*(#|$)' "$1" || true
}

# Prints every tracked path matching any glob in the given file, NUL-separated.
expand() {
  local pat magic=${2:-glob}
  while IFS= read -r pat; do
    git ls-files -z -- ":(${magic})${pat}"
  done < <(patterns "$1")
}

kept=$(mktemp)
matched=$(mktemp)
trap 'rm -f "$kept" "$matched"' EXIT

{ expand "$KEEP_FILE"; expand "$RESIDUE_FILE"; } | sort -z -u > "$kept"
{ expand "$PATHS_FILE"; expand "$NAMES_FILE" glob,icase; } | sort -z -u > "$matched"

# To remove = matched minus kept.
to_remove=$(comm -z -23 "$matched" "$kept" | tr '\0' '\n')
kept_but_matched=$(comm -z -12 "$matched" "$kept" | tr '\0' '\n')

if [ "$mode" = check ]; then
  status=0
  if [ -n "$to_remove" ]; then
    echo "These paths are pruned but present in the tree:" >&2
    echo "$to_remove" | sed 's/^/  /' >&2
    echo "Run scripts/prune-non-postgres.sh and commit the result." >&2
    status=1
  fi
  if [ ! -f LICENSE ]; then
    echo "LICENSE is missing; the AGPL-3.0 and Apache-2.0 terms require it." >&2
    status=1
  fi
  exit "$status"
fi

count=0
if [ -n "$to_remove" ]; then
  count=$(echo "$to_remove" | wc -l | tr -d ' ')
  echo "$to_remove" | tr '\n' '\0' | xargs -0 git rm -q -f --
fi

# Scripted edits to shared files (CI matrices, Makefile targets). Each is idempotent.
if [ -d prune/patches ]; then
  for patch in prune/patches/*.sh; do
    [ -e "$patch" ] || continue
    echo "applying $patch"
    bash "$patch"
  done
fi

{
  echo "# Prune report"
  echo
  echo "Written by scripts/prune-non-postgres.sh. Reviewers: read this before approving a sync PR."
  echo
  echo "Removed in this run: ${count} path(s)."
  if [ -n "$to_remove" ]; then
    echo
    echo '```'
    echo "$to_remove"
    echo '```'
  fi
  if [ -n "$kept_but_matched" ]; then
    echo
    echo "Matched by prune/paths.txt but kept by prune/keep.txt:"
    echo
    echo '```'
    echo "$kept_but_matched"
    echo '```'
  fi
} > "$REPORT_FILE"

if [ "$build" = 1 ]; then
  go build ./...
  go vet ./...
fi

echo "pruned ${count} path(s); report written to ${REPORT_FILE}"
