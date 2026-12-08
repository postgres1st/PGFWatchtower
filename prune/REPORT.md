# Prune report

Written by scripts/prune-non-postgres.sh. Reviewers: read this before approving a sync PR.

Removed in this run: 5 path(s).

```
.github/workflows/agent-ami-factory.yml
.github/workflows/claude.yml
build/packer/ansible/requirements.yml
build/packer/scripts/check.sh
build/packer/smoke/smoke.pkr.hcl
```

Matched by prune/paths.txt but kept by prune/keep.txt:

```
.github/workflows/admin-tests.yml
.github/workflows/agent-tests.yml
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
