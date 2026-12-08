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

# With every job type removed the function body would not compile (unused timeout) or vet
# (unreachable StartJob), so reduce it to rejecting the job. Matches only the unreduced form.
s = open(p).read()
pat = re.compile(
    r"func \(c \*Client\) handleStartJobRequest\(p \*agentv1\.StartJobRequest\) error \{\n"
    r"\terr := p\.Timeout\.CheckValid\(\)\n\tif err != nil \{\n\t\treturn err\n\t\}\n"
    r"\ttimeout := p\.Timeout\.AsDuration\(\)\n\n\tvar job jobs\.Job\n"
    r"\tswitch j := p\.Job\.\(type\) \{\n\tdefault:\n\t\treturn fmt\.Errorf\(\"unknown job type: %T\", j\)\n\t\}\n\n"
    r"\treturn c\.runner\.StartJob\(job\)\n\}"
)
new = (
    "func (c *Client) handleStartJobRequest(p *agentv1.StartJobRequest) error {\n"
    "\t// Backup and restore jobs were pruned from this distribution (PostgreSQL only).\n"
    "\treturn fmt.Errorf(\"unknown job type: %T\", p.Job)\n}"
)
s = pat.sub(new, s)
open(p, "w").write(s)

# The jobs package is no longer referenced once the job cases are gone.
s = open(p).read()
if "jobs." not in s:
    s = s.replace('\t"github.com/percona/pmm/agent/runner/jobs"\n', "")
open(p, "w").write(s)
