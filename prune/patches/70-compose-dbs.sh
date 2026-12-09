#!/usr/bin/env bash
# Removes the MySQL, MongoDB and Valkey services from the dev compose files.
set -euo pipefail
python3 "$(dirname "$0")/70-compose-dbs.py"
