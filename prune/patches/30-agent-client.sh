#!/usr/bin/env bash
set -euo pipefail
python3 prune/patches/30-agent-client.py
gofmt -w agent/client/client.go
