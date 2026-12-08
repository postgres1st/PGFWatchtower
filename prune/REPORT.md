# Prune report

Written by scripts/prune-non-postgres.sh. Reviewers: read this before approving a sync PR.

Removed in this run: 43 path(s).

```
admin/commands/inventory/add_agent_mongodb_exporter.go
admin/commands/inventory/add_agent_mysqld_exporter.go
admin/commands/inventory/add_agent_mysqld_exporter_test.go
admin/commands/inventory/add_agent_proxysql_exporter.go
admin/commands/inventory/add_agent_qan_mongodb_mongolog_agent.go
admin/commands/inventory/add_agent_qan_mongodb_profiler_agent.go
admin/commands/inventory/add_agent_qan_mysql_perfschema_agent.go
admin/commands/inventory/add_agent_qan_mysql_slowlog_agent.go
admin/commands/inventory/add_agent_rta_mongodb.go
admin/commands/inventory/add_agent_valkey_exporter.go
admin/commands/inventory/add_service_mongodb.go
admin/commands/inventory/add_service_mongodb_test.go
admin/commands/inventory/add_service_mysql.go
admin/commands/inventory/add_service_mysql_test.go
admin/commands/inventory/add_service_proxysql.go
admin/commands/inventory/add_service_proxysql_test.go
admin/commands/inventory/add_service_valkey.go
admin/commands/inventory/add_service_valkey_test.go
admin/commands/inventory/change_agent_mongodb_exporter.go
admin/commands/inventory/change_agent_mongodb_exporter_test.go
admin/commands/inventory/change_agent_mysqld_exporter.go
admin/commands/inventory/change_agent_mysqld_exporter_test.go
admin/commands/inventory/change_agent_proxysql_exporter.go
admin/commands/inventory/change_agent_proxysql_exporter_test.go
admin/commands/inventory/change_agent_qan_mongodb_mongolog_agent.go
admin/commands/inventory/change_agent_qan_mongodb_mongolog_agent_test.go
admin/commands/inventory/change_agent_qan_mongodb_profiler_agent.go
admin/commands/inventory/change_agent_qan_mongodb_profiler_agent_test.go
admin/commands/inventory/change_agent_qan_mysql_perfschema_agent.go
admin/commands/inventory/change_agent_qan_mysql_perfschema_agent_test.go
admin/commands/inventory/change_agent_qan_mysql_slowlog_agent.go
admin/commands/inventory/change_agent_qan_mysql_slowlog_agent_test.go
admin/commands/inventory/change_agent_rta_mongodb.go
admin/commands/inventory/change_agent_rta_mongodb_test.go
admin/commands/inventory/change_agent_valkey_exporter.go
admin/commands/inventory/change_agent_valkey_exporter_test.go
admin/commands/management/add_mongodb.go
admin/commands/management/add_mongodb_test.go
admin/commands/management/add_mysql.go
admin/commands/management/add_mysql_test.go
admin/commands/management/add_proxysql.go
admin/commands/management/add_valkey.go
admin/commands/management/add_valkey_test.go
```

Matched by prune/paths.txt but kept by prune/keep.txt:

```
.github/workflows/go-build.yml
.github/workflows/prune-guard.yml
.github/workflows/unit-tests.yml
```
