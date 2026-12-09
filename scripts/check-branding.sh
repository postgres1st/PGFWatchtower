#!/usr/bin/env bash
#
# Fails when text a customer reads or types names Percona or PMM.
#
#   scripts/check-branding.sh
#
# The sync from percona/pmm brings back upstream wording with every release, so this
# runs in CI and fails on any hit. It looks only at surfaces a customer sees: UI message
# files and HTML, string literals in the admin CLI, agent commands and shared utils, package metadata
# and dashboard titles. Identifiers that stay `pmm` by design (module path, PMM_*
# variables, pmm_* metrics, database names) are not matched: see docs/pfw-identifier-map.md.
#
# A hit that is correct goes in prune/branding-allow.txt: `path:fixed text` forgives lines
# of that file containing the text, a bare `path` forgives the whole file.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

# Percona anywhere, the product name as a word, and the command names that no longer exist.
PATTERN='Percona|\bPMM\b|pmm-(admin|agent|server|client)\b'
ALLOW=prune/branding-allow.txt

hits=$(
  {
    git grep -nIE "$PATTERN" -- \
      'ui/*.messages.ts' 'ui/*.messages.tsx' 'ui/*index.html' \
      ':!*node_modules*' ':!*.test.*' |
      grep -vE '^[^:]+:[0-9]+:[[:space:]]*(//|/?\*)' || true
    git grep -nIE "$PATTERN" -- 'admin/*.go' 'agent/commands/*.go' 'utils/*.go' \
      ':!*_test.go' ':!*.pb.go' ':!*/json/client/*' ':!*/testdata/*' |
      grep -vE '^[^:]+:[0-9]+:[[:space:]]*//' | grep -vE '^[^:]+:[0-9]+:.*[[:space:]]//.*('"$PATTERN"')' || true
    git grep -nIE "^(Description|Summary)[ =:].*($PATTERN)" -- 'build/packages/*' || true
    git grep -nIE "\"(title|description)\": *\"[^\"]*($PATTERN)" -- 'dashboards/dashboards/*.json' || true
  } | sort -u
)

if [ -f "$ALLOW" ]; then
  hits=$(awk '
    NR==FNR {
      if ($0 == "" || $0 ~ /^#/) next
      c = index($0, ":")
      if (c == 0) { whole[$0] = 1 } else { a[substr($0, 1, c - 1)] = a[substr($0, 1, c - 1)] "\n" substr($0, c + 1) }
      next
    }
    {
      c = index($0, ":"); path = substr($0, 1, c - 1)
      if (path in whole) next
      n = split(a[path], t, "\n"); keep = 1
      for (i = 1; i <= n; i++) if (t[i] != "" && index($0, t[i])) keep = 0
      if (keep) print
    }' "$ALLOW" <(printf '%s\n' "$hits") | sed '/^$/d')
fi

if [ -n "$hits" ]; then
  echo "Customer-visible text names Percona or PMM:" >&2
  printf '%s\n' "$hits" >&2
  echo >&2
  echo "Reword it to Postgres1st WatchTower, pfw-admin or pfw-agent, or add a justified" >&2
  echo "line to $ALLOW." >&2
  exit 1
fi
echo "No customer-visible Percona or PMM text."
