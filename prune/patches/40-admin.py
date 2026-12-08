#!/usr/bin/env python3
"""Remove MySQL/MongoDB/ProxySQL/Valkey commands from pmm-admin registration, tests and bootstrap. Idempotent."""
import re

NAMES = r"(MongoDB|MySQL|ProxySQL|Valkey|Mongodb|Mysqld|Proxysql)"

def filt(path, drop):
    lines = open(path).read().split("\n")
    out = [l for l in lines if not drop(l)]
    open(path, "w").write("\n".join(out))

# Kong struct fields that reference removed command types.
filt("admin/commands/management/add.go",
     lambda l: re.search(r"\bAdd%sCommand\b" % NAMES, l) and "cmd:" in l)
filt("admin/commands/inventory/inventory.go",
     lambda l: re.search(r"\b(Add|Change)(Agent|Service)\w*%s\w*Command\b" % NAMES, l) and "cmd:" in l)

# Bootstrap: the query-source constants lived in the removed commands.
p = "admin/cmd/bootstrap.go"
s = open(p).read()
s = re.sub(r"\tmysqlQuerySources := \[\]string\{.*?\n\t\}\n\n", "", s, flags=re.S)
s = re.sub(r"\tmongoDBQuerySources := \[\]string\{.*?\n\t\}\n\n", "", s, flags=re.S)
s = re.sub(r'\t\t\t"(mysqlQuerySource|mongoDbQuerySource)\w+":[^\n]*\n', "", s)
open(p, "w").write(s)

# The socket/host/port test only needs some command that implements the getter interface.
p = "admin/commands/management/add_test.go"
s = open(p).read()
s = s.replace("AddMongoDBCommand", "AddPostgreSQLCommand")
open(p, "w").write(s)
