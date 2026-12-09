#!/usr/bin/env bash
#
# Ratchet on files that mention another database. Counts the lines naming MySQL,
# MongoDB, ProxySQL, Valkey, MariaDB, PSMDB, PXC, Galera or XtraBackup in every tracked
# file and compares them with prune/content-baseline.txt ("<count><TAB><path>").
#
#   scripts/check-non-postgres-content.sh            fail if a file NOT in the baseline mentions
#                                                    another database; warn when a baselined file's
#                                                    count grew (prune-guard runs this)
#   scripts/check-non-postgres-content.sh --update   rewrite the baseline from the working tree;
#                                                    use it only to shrink the list after a clean-up
#
# Generated code, lock files, prune/ and this script itself are skipped.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

BASELINE=prune/content-baseline.txt
REGEX='mysql|mongo|proxysql|valkey|mariadb|psmdb|pxc|xtrabackup|galera'

current() {
  git grep -ciE "$REGEX" -- . \
    ':!prune' ':!scripts/check-non-postgres-content.sh' ':!go.sum' ':!*pnpm-lock.yaml' ':!*package-lock.json' ':!*yarn.lock' \
    ':!*.pb.go' ':!*.pb.gw.go' ':!*.pb.validate.go' ':!*/json/client/*' \
    ':!api/descriptor.bin' ':!*.svg' ':!*.png' ':!*.jpg' \
    | sed -E 's/^(.*):([0-9]+)$/\2\t\1/' | sort -t "$(printf '\t')" -k2
}

if [ "${1:-}" = "--update" ]; then
  current > "$BASELINE"
  echo "wrote $(wc -l < "$BASELINE" | tr -d ' ') files to $BASELINE"
  exit 0
fi

cur=$(mktemp)
trap 'rm -f "$cur"' EXIT
current > "$cur"

status=0
new=$(awk -F'\t' 'NR==FNR { seen[$2]=1; next } !($2 in seen) { print $2 " (" $1 " lines)" }' "$BASELINE" "$cur")
if [ -n "$new" ]; then
  echo "These files mention another database and are not in $BASELINE:" >&2
  echo "$new" | sed 's/^/  /' >&2
  echo "Remove the reference, prune the file, or (reviewer's call) add it to prune/non-postgres-names.txt." >&2
  status=1
fi

grew=$(awk -F'\t' 'NR==FNR { base[$2]=$1; next } ($2 in base) && $1 > base[$2] { print $2 ": " base[$2] " -> " $1 }' "$BASELINE" "$cur")
if [ -n "$grew" ]; then
  echo "Warning: these baselined files mention another database more often than before:" >&2
  echo "$grew" | sed 's/^/  /' >&2
fi
exit "$status"
