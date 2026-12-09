# Postgres1st WatchTower 3.9.0 rc1 — release notes

**Postgres1st WatchTower** — PostgreSQL monitoring and query analytics, delivered as a
signed package repository you install on your own RHEL, Rocky Linux or AlmaLinux 9
server. No internet access is required on that server, and no container runtime is
involved.

This is a **release candidate**. It is the build intended to become 3.9.0 unless testing
finds a defect. `3.9.0~rc1` sorts above `3.9.0~beta2` and below `3.9.0`, so a beta2 host
upgrades to rc1, and rc1 upgrades to 3.9.0, in place with `dnf upgrade`.

---

## What changed since beta2

**Updated upstream base.** The code derived from Percona Monitoring and Management now
tracks upstream 3.11.0.

**Nothing is sent to Percona.** Telemetry and update checks are forced
off in the shipped service unit, using `PFW_ENABLE_TELEMETRY=false` and
`PFW_ENABLE_UPDATES=false`. The older `PMM_ENABLE_TELEMETRY` and `PMM_ENABLE_UPDATES`
names are still accepted. The Percona platform address has no default, so no Percona host
is contacted. The Settings page describes telemetry in Postgres1st terms.

**The ServiceNow connection tab stays hidden.** The shipped unit sets
`PMM_ENABLE_EXTENSIONS=false`.

**Product wording.** User-visible text in the web interface, the `pfw-admin` and
`pfw-agent` commands and package metadata name Postgres1st WatchTower and the `pfw-*`
commands that exist, rather than PMM or Percona. A check in the repository fails when such
wording returns.

**Grafana starts on the native layout.** The ClickHouse data source used by Query
Analytics now reads its password from the service environment. A build taken from the
upstream 3.11.0 base before this change stopped Grafana from starting on a systemd host.

---

## Known limitations

The limitations stated in the
[beta2 release notes](pfw-3.9.0-beta2.md#known-limitations) apply to this release unless
this page says otherwise: scale is not characterised, low-disk, low-memory and
interrupted-install behaviour are untested, the RDS and Azure exporters are not
authenticated, container and Helm deployment are not part of the release, and a bundle
installs only on the architecture it was built for. Read that section before deploying.

**Back up `/srv/.pfw-secrets`.** It holds the generated bootstrap credentials, is a hidden
mode 0700 directory, and is skipped by `cp -r /srv/*` and by `tar` or `rsync` invocations
that do not include `.[!.]*`.

---

## Licensing

WatchTower is built on Percona Monitoring and Management and Grafana, and is distributed
under the **GNU Affero General Public License, version 3**. Everything Postgres1st builds
is AGPLv3, as is the Grafana it embeds. The remainder are Apache 2.0 (ClickHouse,
VictoriaMetrics) and the PostgreSQL License (PostgreSQL). Each package declares its own
licence — `rpm -qi <package>` reports it.

The AGPL entitles you to the corresponding source for the AGPL components. Contact
Postgres1st to obtain it.

## Support

Report problems to Postgres1st with the output of:

```bash
curl -sk -o /dev/null -w '%{http_code}\n' https://127.0.0.1:8443/v1/readyz
systemctl --failed
journalctl -u pfw-managed -n 200
```
