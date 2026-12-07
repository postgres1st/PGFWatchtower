#!/usr/bin/env python3
"""Remove MySQL/MongoDB action and backup-job dispatch from agent/client/client.go. Idempotent."""
import re

p = "agent/client/client.go"
lines = open(p).read().split("\n")
pat = re.compile(
    r"^\tcase \*agentv1\.(StartActionRequest_(Mysql|Mongodb|PtMysql|PtMongodb)\w*"
    r"|StartJobRequest_(Mysql|Mongodb)\w*):"
)
out, skipping = [], False
for ln in lines:
    if re.match(r"^\t(case |default:)", ln):
        skipping = bool(pat.match(ln))
    if not skipping:
        out.append(ln)
open(p, "w").write("\n".join(out))
