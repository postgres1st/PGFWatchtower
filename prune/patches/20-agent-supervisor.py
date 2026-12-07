#!/usr/bin/env python3
"""Remove MySQL/MongoDB/ProxySQL/Valkey agent wiring from agent/agents/supervisor. Idempotent."""
import re, sys

TYPES = [
    "QAN_MYSQL_PERFSCHEMA_AGENT", "QAN_MYSQL_SLOWLOG_AGENT",
    "QAN_MONGODB_PROFILER_AGENT", "QAN_MONGODB_MONGOLOG_AGENT", "RTA_MONGODB_AGENT",
    "MYSQLD_EXPORTER", "MONGODB_EXPORTER", "PROXYSQL_EXPORTER", "VALKEY_EXPORTER",
]
IMPORTS = ["agents/mongodb/", "agents/mysql/"]
REGEXPS = ["mysqldExporterRegexp", "proxysqlExporterRegexp", "valkeyExporterRegexp", "mongodbExporterRegexp"]

def drop_cases(lines):
    out, skipping = [], False
    pat = re.compile(r"^\tcase inventoryv1\.AgentType_AGENT_TYPE_(%s):" % "|".join(TYPES))
    for ln in lines:
        if re.match(r"^\t(case |default:)", ln):
            skipping = bool(pat.match(ln))
        if not skipping:
            out.append(ln)
    return out

p = "agent/agents/supervisor/supervisor.go"
src = open(p).read().split("\n")
src = [l for l in src if not any(i in l for i in IMPORTS)]
src = drop_cases(src)
open(p, "w").write("\n".join(src))

p = "agent/agents/supervisor/deps.go"
src = open(p).read().split("\n")
src = [l for l in src if not any(l.lstrip().startswith(r + " ") for r in REGEXPS)]
open(p, "w").write("\n".join(src))

# agent/main_test.go lists packages that must not be imported by the agent binary; drop the removed ones.
p = "agent/main_test.go"
src = open(p).read().split("\n")
src = [l for l in src if not any(i.rstrip("/") in l for i in IMPORTS)]
open(p, "w").write("\n".join(src))

# supervisor tests use the MySQL exporter as a generic example process; use the PostgreSQL one instead.
p = "agent/agents/supervisor/supervisor_test.go"
s = open(p).read()
for a, b in [("AGENT_TYPE_MYSQLD_EXPORTER", "AGENT_TYPE_POSTGRES_EXPORTER"),
             ("MySQLdExporter", "PostgresExporter"),
             ("mysqld_exporter", "postgres_exporter"),
             ("mysql_exporter", "postgres_exporter")]:
    s = s.replace(a, b)
open(p, "w").write(s)
