#!/usr/bin/env bash
# Remove non-PostgreSQL exporter, tool and collector lines from packaging. Idempotent.
set -euo pipefail
f=build/packages/deb/files
if [ -f "$f" ]; then
  sed -i -E '/(mysqld_exporter|mongodb_exporter|proxysql_exporter|valkey_exporter|pt-mysql-summary|pt-mongodb-summary|queries-mysqld|custom-queries\/mysql)/d' "$f"
fi
v=build/scripts/vars
if [ -f "$v" ]; then
  sed -i -E '/redis_exporter/d' "$v"
fi
