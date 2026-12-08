# Prune report

Written by scripts/prune-non-postgres.sh. Reviewers: read this before approving a sync PR.

Removed in this run: 35 path(s).

```
admin/commands/management/update_mongodb.go
admin/commands/management/update_mysql.go
admin/commands/management/update_proxysql.go
admin/commands/management/update_valkey.go
agent/testscripts/mongo_arbiter.sh
dashboards/dashboards/MongoDB/MongoDB_ClusterSync_Details.json
dashboards/dashboards/MongoDB/MongoDB_Top_Queries.json
documentation/api/extensions-inventory/nodes.md
documentation/api/extensions-inventory/overview.md
documentation/api/extensions-inventory/schemas-tables.md
documentation/api/extensions-inventory/services.md
documentation/api/extensions-tasks/connectivity-check.md
documentation/api/extensions-tasks/execute-task.md
documentation/api/extensions-tasks/list-tasks.md
documentation/api/extensions-tasks/overview.md
documentation/api/extensions-tasks/periodic-tasks.md
documentation/api/extensions-tasks/task-history.md
documentation/docs/advisors/checks/mongodb-authentication.md
documentation/docs/advisors/checks/mongodb-cve-2025-14847.md
documentation/docs/advisors/checks/mongodb-cve-version.md
documentation/docs/advisors/checks/mongodb-eol.md
documentation/docs/advisors/checks/mongodb-unsupported-version.md
documentation/docs/advisors/checks/mysql-ahi-efficiency-performance-basic-check.md
documentation/docs/advisors/checks/mysql-automatic-expired-password.md
documentation/docs/advisors/checks/mysql-private-networks-only.md
documentation/docs/advisors/checks/mysql-test-database.md
documentation/docs/advisors/checks/mysql-version.md
documentation/docs/apps/mysql-backup.md
documentation/docs/images/PMM_MongoDB_ClusterSync_Details.png
documentation/docs/images/PMM_MongoDB_Instances_Overview.png
documentation/docs/images/apps_mysql_backups.png
documentation/docs/images/dashboard-mongodb-unused-indexes.png
documentation/docs/reference/dashboards/dashboard-mongodb-clustersync-details.md
documentation/docs/reference/dashboards/dashboard-mongodb-top-queries.md
documentation/docs/use/mongodb-operations.md
```

Matched by prune/paths.txt but kept by prune/keep.txt:

```
.github/workflows/admin-tests.yml
.github/workflows/agent-tests.yml
.github/workflows/api-regen.yml
.github/workflows/cve-watch.yml
.github/workflows/dashboards-tests.yml
.github/workflows/go-build.yml
.github/workflows/pg-integration.yml
.github/workflows/prune-guard.yml
.github/workflows/qan-api2-tests.yml
.github/workflows/release-build.yml
.github/workflows/release-test.yml
.github/workflows/ui-tests.yml
.github/workflows/unit-tests.yml
.github/workflows/upstream-sync.yml
.github/workflows/vmproxy-tests.yml
```
