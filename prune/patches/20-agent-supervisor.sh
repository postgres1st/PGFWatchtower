#!/usr/bin/env bash
set -euo pipefail
python3 prune/patches/20-agent-supervisor.py
gofmt -w agent/agents/supervisor agent/main_test.go
