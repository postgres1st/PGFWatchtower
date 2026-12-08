#!/usr/bin/env bash
set -euo pipefail
python3 prune/patches/41-admin-update.py
gofmt -w admin/commands/management/update.go admin/commands/management/update_test.go
