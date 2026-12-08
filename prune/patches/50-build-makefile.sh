#!/usr/bin/env bash
# build/packer/ is pruned, so drop the Makefile targets and variables that drive it.
set -euo pipefail
f=build/Makefile
[ -f "$f" ] || exit 0
# Everything between the two PACKER marker lines, markers included.
sed -i '/^## -* PACKER -*$/,/^## -* PACKER -*$/d' "$f"
sed -i -e '/^export PACKER_CACHE_DIR/d' -e '/^export PACKER_VERSION/d' \
       -e '/^# check available versions at https:\/\/vagrantcloud.com/d' \
       -e '/^export BOX_VERSION/d' -e '/^export PMM_SERVER_IMAGE/d' "$f"
