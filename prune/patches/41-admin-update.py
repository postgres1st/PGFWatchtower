#!/usr/bin/env python3
"""Remove MySQL/MongoDB/ProxySQL/Valkey from `pfw-admin update`: Kong fields and their tests. Idempotent."""
import re

NAMES = r"(MongoDB|MySQL|ProxySQL|Valkey)"

p = "admin/commands/management/update.go"
lines = open(p).read().split("\n")
lines = [l for l in lines if not (re.search(r"\bUpdate%sCommand\b" % NAMES, l) and "cmd:" in l)]
open(p, "w").write("\n".join(lines))

p = "admin/commands/management/update_test.go"
s = open(p).read()
s = re.sub(r"func TestUpdate%s\(t \*testing\.T\) \{.*?\n\}\n\n?" % NAMES, "", s, flags=re.S)
open(p, "w").write(s)
