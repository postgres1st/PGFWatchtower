#!/usr/bin/env bash
# The MySQL and MongoDB Percona Toolkit summary tools are pruned, so drop their path
# settings, defaults, flags and the matching test expectations from the agent config.
set -euo pipefail
pat='PTMySQLSummary|PTMongoDBSummary|PT_MYSQL_SUMMARY|PT_MONGODB_SUMMARY'
for f in agent/config/config.go agent/config/config_test.go; do
  [ -f "$f" ] || continue
  sed -i -E "/$pat/d" "$f"
  gofmt -w "$f"
done
