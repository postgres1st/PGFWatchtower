#!/usr/bin/env bash
set -euo pipefail
python3 prune/patches/40-admin.py
gofmt -w admin/commands/management/add.go admin/commands/inventory/inventory.go admin/cmd/bootstrap.go admin/commands/management/add_test.go
