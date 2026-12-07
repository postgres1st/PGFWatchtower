# Prune report

Written by scripts/prune-non-postgres.sh. Reviewers: read this before approving a sync PR.

Removed in this run: 26 path(s).

```
agent/runner/actions/mongodb_explain_action.go
agent/runner/actions/mongodb_explain_action_test.go
agent/runner/actions/mongodb_query_admincommand_action.go
agent/runner/actions/mongodb_query_admincommand_action_test.go
agent/runner/actions/mysql_explain_action.go
agent/runner/actions/mysql_explain_action_test.go
agent/runner/actions/mysql_query_select_action.go
agent/runner/actions/mysql_query_select_action_test.go
agent/runner/actions/mysql_query_show_action.go
agent/runner/actions/mysql_query_show_action_test.go
agent/runner/actions/mysql_show_create_table_action.go
agent/runner/actions/mysql_show_create_table_action_test.go
agent/runner/actions/mysql_show_index_action.go
agent/runner/actions/mysql_show_index_action_test.go
agent/runner/actions/mysql_show_table_status_action.go
agent/runner/actions/mysql_show_table_status_action_test.go
agent/runner/actions/pt_mysql_summary_action.go
agent/runner/actions/pt_mysql_summary_action_test.go
agent/runner/jobs/mongodb_backup_job.go
agent/runner/jobs/mongodb_backup_job_test.go
agent/runner/jobs/mongodb_restore_job.go
agent/runner/jobs/mysql_backup_job.go
agent/runner/jobs/mysql_restore_job.go
agent/runner/jobs/pbm_helpers.go
agent/runner/jobs/pbm_helpers_test.go
agent/runner/jobs/pbm_job_logger.go
```

Matched by prune/paths.txt but kept by prune/keep.txt:

```
.github/workflows/go-build.yml
.github/workflows/prune-guard.yml
.github/workflows/unit-tests.yml
```
