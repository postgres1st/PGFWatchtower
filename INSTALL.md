# Installing Postgres1st WatchTower 3.9.0-rc1

## 1. What it is

Postgres1st WatchTower monitors PostgreSQL servers. It shows dashboards and a list of the queries that take the most time
(Query Analytics, or QAN). It has two parts, and both come in one file:

| Part | Package | Install it on |
|---|---|---|
| Server | `pfw-server` | One machine of its own |
| Agent | `pfw-agent` | Each PostgreSQL machine you want to monitor |

| | |
|---|---|
| Version | 3.9.0-rc1, a release candidate |
| Operating system | RHEL 9, Rocky Linux 9 or AlmaLinux 9, with systemd. Tested on Rocky Linux 9. |
| Processor | `x86_64` or `aarch64`. Each has its own file. This guide uses `x86_64`. |
| What it monitors | PostgreSQL only. Other databases are refused. |
| PostgreSQL versions | This guide was tested with 18. The agent's automated tests cover 14 to 18. Officially supported versions: **TO CONFIRM** |

## 2. Before you start

**Server hardware:**

| | |
|---|---|
| CPU and memory | At least 2 vCPU and 4 GB. Use 4 vCPU and 8 GB for more than a few PostgreSQL servers. |
| Disk | 5 GB free, plus about 1 GB for each monitored server each month, under `/srv` |

**Access:** a user with `sudo` on each machine, and a PostgreSQL superuser on each database you want to monitor.

**Ports:**

| Port | On | Who needs to reach it |
|---|---|---|
| 8443/tcp | Server | Your browser and every agent |
| 8080/tcp | Server | Nobody. It redirects to 8443. |
| 42000-42010/tcp | Agent machines | Nobody, in this setup. They listen on 127.0.0.1 only. |

The server also runs its own PostgreSQL on port 5432. If that port is in use, the installation asks for another one.

**Network:** no internet access is needed. `dnf` must be able to reach your usual operating system repositories, or an
internal mirror, for packages such as `nginx` and `perl`. If a machine has no repository at all, run
`fetch-os-dependencies.sh` from the bundle on a connected machine. The
[server guide](https://github.com/postgres1st/PGFWatchtower/blob/main/build/packages/pfw-airgap-INSTALL.md) explains how.

## 3. Download and verify

Download **all four files** from the
[3.9.0-rc1 release](https://github.com/postgres1st/pgf-uat-builds/releases/tag/pgf-watchtower-3.9.0-rc1). The repository is
private, so sign in to GitHub with an account that has access.

| File | What it is |
|---|---|
| `pfw-server-el9-x86_64.tar.gz` | The bundle. Its name says `server`, but it also holds the agent. |
| `SHA256SUMS` | The checksums of the other three files |
| `KNOWN-ISSUES.md` | Known issues. Read it before you start. |
| `INSTALL.md` | This guide |

Put all four in `~/watchtower`, on the server and on each PostgreSQL machine. `SHA256SUMS` lists the other three, so the
check fails if one of them is missing. Then check them:

```bash
mkdir -p ~/watchtower && cd ~/watchtower
sha256sum -c SHA256SUMS
```

Expected, in any order:

```text
pfw-server-el9-x86_64.tar.gz: OK
INSTALL.md: OK
KNOWN-ISSUES.md: OK
```

If a line says `FAILED`, stop and download that file again. `No such file or directory` means that you have not
downloaded that file.

Unpack it in `/opt`:

```bash
sudo mkdir -p /opt/watchtower-3.9.0-rc1
sudo tar xzf ~/watchtower/pfw-server-el9-x86_64.tar.gz -C /opt/watchtower-3.9.0-rc1 --no-same-owner
ls /opt/watchtower-3.9.0-rc1/pfw-repo
```

Expected: a list of `.rpm` files and a directory named `repodata`. Warnings such as
`Ignoring unknown extended header keyword` are harmless.

## 4. Install the server

Do this on the server machine only.

**a. Is your bundle signed?**

```bash
ls /opt/watchtower-3.9.0-rc1/pfw-repo/RPM-GPG-KEY-postgres1st 2>/dev/null || echo "unsigned"
```

**b. If it printed `unsigned`** (the rc1 test bundle is), tell `dnf` not to look for signatures:

```bash
sudo tee /etc/yum.repos.d/pfw.repo <<'EOF'
[pfw]
name=Postgres1st WatchTower
baseurl=file:///opt/watchtower-3.9.0-rc1/pfw-repo
enabled=1
gpgcheck=0
EOF
```

> **About `gpgcheck=0`:** with this setting, `dnf` cannot tell whether a package really comes from Postgres1st. The
> checksum in section 3 is then your only check, so do not skip it. Use `gpgcheck=0` only for unsigned test bundles,
> and never for a production server. With `gpgcheck=1`, an unsigned bundle fails with `is not signed`.

**If it printed the name of the key file**, use the key. First compare its fingerprint with the one published with the
release (where it is published: **TO CONFIRM**):

```text
gpg --show-keys --with-fingerprint /opt/watchtower-3.9.0-rc1/pfw-repo/RPM-GPG-KEY-postgres1st
sudo rpm --import /opt/watchtower-3.9.0-rc1/pfw-repo/RPM-GPG-KEY-postgres1st
sudo tee /etc/yum.repos.d/pfw.repo <<'EOF'
[pfw]
name=Postgres1st WatchTower
baseurl=file:///opt/watchtower-3.9.0-rc1/pfw-repo
enabled=1
gpgcheck=1
gpgkey=file:///opt/watchtower-3.9.0-rc1/pfw-repo/RPM-GPG-KEY-postgres1st
EOF
```

**c. Install:**

```bash
sudo dnf -y --enablerepo=pfw install pfw-server
```

Expected: the output ends with `Complete!`. If port 5432 is in use on this machine, choose another port for WatchTower's own
database:

```text
sudo PFW_POSTGRES_PORT=5433 dnf -y --enablerepo=pfw install pfw-server
```

## 5. Configure the server

**Firewall.** If `firewalld` runs on the server, open port 8443:

```text
sudo firewall-cmd --permanent --add-port=8443/tcp
sudo firewall-cmd --reload
```

Everything else can wait until the server runs. Before other people use it:

- **Change the admin password.** Sign in (section 6), open your profile and change it there.
- **Install your own certificate.** The server starts with a self-signed one, so browsers show a warning.
- **Set how long data is kept.** The default is 30 days. Change it under **Configuration > Settings**.
- **Back up `/srv`**, including the hidden directory `/srv/.pfw-secrets`. It holds the generated passwords.

The [server guide](https://github.com/postgres1st/PGFWatchtower/blob/main/build/packages/pfw-airgap-INSTALL.md#configure-for-production) has the steps for each one.

## 6. Start and verify

### Start the server

```bash
sudo systemctl enable --now pfw.target
```

The first start creates databases and a certificate. Allow a few minutes, then check it:

```bash
curl -sk -o /dev/null -w '%{http_code}\n' https://127.0.0.1:8443/v1/readyz
systemctl list-units --failed --no-legend 'pfw*'
```

Expected: `200`, and nothing after it. If you see another number, wait a minute and try again.

Read the admin password:

```bash
sudo sed -n 's/^GF_SECURITY_ADMIN_PASSWORD=//p' /srv/.pfw-secrets/grafana.env
```

Open `https://YOUR_SERVER:8443/` in a browser, accept the certificate warning, and sign in as `admin`.

### Add a PostgreSQL server

Do these steps on the **PostgreSQL machine**.

**a. Load `pg_stat_statements`.** It collects the query statistics, and it comes with PostgreSQL. See what is loaded now:

```bash
sudo -iu postgres psql -d postgres -Atc "SHOW shared_preload_libraries"
```

If the list does not contain `pg_stat_statements`, add it to the list in the PostgreSQL configuration. Keep the names
that are already there. For example:

```text
shared_preload_libraries = 'pg_stat_statements'
```

Then restart PostgreSQL. Your applications lose their connections for a moment.

> **On PGF PostgreSQL Server**, the user is `postgres1st`, the program is `/usr/pgfsql-18/bin/psql`, and the setting is in
> `/var/lib/pgfsql/18/data/postgresql.pgf.conf`. PGF Server already loads `pg_stat_monitor`, which gives more detail.
> You can use it instead: run `CREATE EXTENSION pg_stat_monitor` in step b, and use `--query-source=pgstatmonitor`
> in step d.

**b. Create the monitoring role and the extension.** Choose your own password.

```bash
sudo -iu postgres psql -d postgres <<'EOF'
CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
CREATE ROLE pfw LOGIN PASSWORD 'CHANGE_THIS_PASSWORD';
GRANT pg_monitor TO pfw;
GRANT USAGE ON SCHEMA public TO pfw;
SELECT extnamespace::regnamespace AS schema FROM pg_extension WHERE extname = 'pg_stat_statements';
EOF
```

Expected: `CREATE EXTENSION`, `CREATE ROLE`, `GRANT ROLE`, `GRANT`, and the schema `public`.

- `pg_monitor` lets the role read statistics. It does not need to be a superuser.
- `USAGE` on the schema lets the role see the extension. Most databases allow this for everyone, but hardened ones often do
  not, and then Query Analytics stays empty.
- If the schema is not `public`, the role also has to search in it. For a schema called `monitoring`:

```sql
GRANT USAGE ON SCHEMA monitoring TO pfw;
ALTER ROLE pfw SET search_path = monitoring, public;
```

**c. Let the role log in with its password.** On RHEL's own PostgreSQL this is always needed, because `pg_hba.conf` uses `ident`
for 127.0.0.1. Add this line to `pg_hba.conf`, **above** the other lines that start with `host`:

```text
host    all    pfw    127.0.0.1/32    scram-sha-256
```

Reload PostgreSQL and check the login. Enter the password when it asks:

```bash
sudo -iu postgres psql -d postgres -Atc "SELECT pg_reload_conf()"
```

```bash
psql "host=127.0.0.1 dbname=postgres user=pfw" -Atc "SELECT count(*) >= 0 FROM pg_stat_statements"
```

Expected: `t` from each command.

If you see `Ident authentication failed`, the new line is missing or too low in the file.

**d. Install the agent and register the machine.** Do section 3 on this machine, and create the same repository file as
in section 4 a and b. Then install the agent. It starts by itself.

```bash
sudo dnf -y --enablerepo=pfw install pfw-agent
```

Set your own values. The commands ask for the two passwords, so they do not end up in your shell history:

```bash
WT_SERVER=watchtower.example.internal
NODE_ADDRESS=10.0.0.21
NODE_NAME=db1
```

```bash
read -rsp 'WatchTower admin password: ' PW; echo
printf '%s' "$PW" | sudo pfw-admin config --server-url=https://admin@$WT_SERVER:8443 \
  --server-password-stdin --server-insecure-tls $NODE_ADDRESS generic $NODE_NAME
```

Expected at the end:

```text
Registered.
Configuration file /opt/postgres1st/watchtower/config/pfw-agent.yaml updated.
Reloading pfw-agent configuration...
Configuration reloaded.
Checking local pfw-agent status...
pfw-agent is running.
```

`--server-insecure-tls` accepts the self-signed certificate. Leave it out when the server has a trusted one.

**e. Register the database:**

```bash
read -rsp 'Password of the pfw role: ' PW; echo
printf '%s' "$PW" | sudo pfw-admin add postgresql --query-source=pgstatements \
  --host=127.0.0.1 --port=5432 --database=postgres --username=pfw --password-stdin \
  --environment=test --cluster=main $NODE_NAME-postgresql
unset PW
```

Expected:

```text
PostgreSQL Service added.
Service ID  : ...
Service name: db1-postgresql
```

### Verify the agent, dashboards and Query Analytics

**Check 1: the agent is connected.** Wait about 15 seconds after you register the database.

```bash
sudo pfw-admin status | grep -E 'Connected|postgres'
```

Expected: `Connected : true`, and the lines for `postgres_exporter` and `postgresql_pgstatements_agent` say `Running`.

**Check 2: the dashboard.** In the browser, open **PostgreSQL Instances Overview** and choose your service. The charts fill
within about two minutes. To check without a browser, run this on the **server**:

```bash
ADMIN_PW=$(sudo sed -n 's/^GF_SECURITY_ADMIN_PASSWORD=//p' /srv/.pfw-secrets/grafana.env)
curl -sk -u "admin:$ADMIN_PW" 'https://127.0.0.1:8443/prometheus/api/v1/query?query=pg_up' | grep -o '"service_name":"[^"]*"' | sort -u
```

Expected: the list contains `"service_name":"db1-postgresql"`. The server's own database, `watchtower-postgresql`, is there too.

**Check 3: Query Analytics.** Run some queries on your database, wait two to three minutes, then open **Query Analytics
(QAN)** in the menu and filter on your service. To check without a browser, run this on the **server**:

```bash
curl -sk -u "admin:$ADMIN_PW" -H 'Content-Type: application/json' https://127.0.0.1:8443/v1/qan/metrics:getReport \
  -d "{\"period_start_from\":\"$(date -u -d '-15 min' +%FT%TZ)\",\"period_start_to\":\"$(date -u +%FT%TZ)\",\"group_by\":\"service_name\",\"columns\":[\"query_time\"],\"order_by\":\"-query_time\",\"limit\":10,\"main_metric\":\"query_time\"}" \
  | grep -oE '"dimension": *"[^"]*"'
```

Expected: the list contains `"dimension": "db1-postgresql"`.

## 7. Upgrade from the previous version

An upgrade keeps your data in `/srv`. Upgrading from an earlier rc1 build was tested. Upgrading from 3.9.0-beta2 is
supported by the package versions but was not tested for this guide: **TO CONFIRM**. There is no upgrade from beta1.

Back up first, on the server:

```bash
sudo systemctl stop pfw.target
sudo tar czf /root/pfw-srv-backup.tar.gz -C / srv
sudo systemctl start pfw.target
```

Do section 3 with the new file, and unpack it in a **new** directory. Then point the repository at it:

```bash
sudo sed -i 's|^baseurl=.*|baseurl=file:///opt/watchtower-3.9.0-rc1/pfw-repo|' /etc/yum.repos.d/pfw.repo
sudo dnf clean all
```

If the new bundle is signed and the old one was not, or the other way round, write the whole file again (section 4 b).

**On the server**, upgrade and restart:

```bash
sudo dnf -y --enablerepo=pfw upgrade 'pfw-*'
sudo systemctl daemon-reload
sudo systemctl restart pfw.target
```

The output contains `Unit pfw-agent.service is masked` and `Error in POSTIN scriptlet in rpm package pfw-agent`. Both are
expected on the server, which runs its own copy of the agent. It must end with `Complete!`.

**On each PostgreSQL machine**, upgrade the agent. Keep it at the same version as the server:

```bash
sudo dnf -y --enablerepo=pfw upgrade pfw-agent
sudo systemctl restart pfw-agent
```

Then do all the checks in section 6 again.

## 8. Uninstall

**On a PostgreSQL machine:** replace `db1-postgresql` with your service name.

```bash
sudo pfw-admin remove postgresql db1-postgresql
sudo dnf -y remove pfw-agent
sudo rm -f /etc/yum.repos.d/pfw.repo
```

Expected: `Service removed.` and then `Complete!`. The database role stays. To remove it, run
`REVOKE USAGE ON SCHEMA public FROM pfw; DROP ROLE pfw;` in the same database.

**On the server:**

```bash
sudo systemctl disable --now pfw.target
sudo systemctl stop pfw-init
sudo dnf -y remove pfw-server pfw-managed pfw-agent pfw-grafana pfw-dashboards
```

Do not skip `stop pfw-init`. If you delete the data and install again without it, the new server does not create its
passwords and databases, and it does not start.

Your monitoring data stays in `/srv`. To delete it as well, first check that nothing else uses `/srv` on this
machine. **This permanently deletes everything in `/srv`**:

```text
sudo sh -c 'rm -rf /srv/* /srv/.pfw-secrets /srv/.postgres_password /srv/.cache'
```

## 9. Troubleshooting

On the server:

```bash
systemctl --failed --no-pager
sudo journalctl -u pfw-init -u pfw-managed -u pfw-grafana -n 50 --no-pager
```

On a PostgreSQL machine:

```bash
sudo pfw-admin status
sudo journalctl -u pfw-agent -n 50 --no-pager
```

| What you see | What to do |
|---|---|
| `is not signed` or a GPG error from `dnf` | The bundle is unsigned. Use `gpgcheck=0`, and read the note in section 4. |
| `nothing provides nginx` or a similar message | `dnf` cannot reach the operating system repositories. See *Network* in section 2. |
| `readyz` does not return 200 | Wait a few minutes after the first start. Then read the log of `pfw-managed`. |
| `pfw-admin config` fails with a certificate error | Use `--server-insecure-tls` while the server has a self-signed certificate. |
| `pfw-admin config` fails with `401` or `Unauthorized` | The admin password is wrong. |
| `pfw-admin add` says `password authentication failed` or `no pg_hba.conf entry` | Repeat step c. |
| `database "postgres" does not exist` | Use the name of an existing database with `--database`, and create the extension in it. PGF Server 18.4 uses `postgres1st`. |
| The dashboards work, but Query Analytics is empty | Run step c again as the `pfw` role. `relation "pg_stat_statements" does not exist` means the extension is missing in this database, or the role has no `USAGE` on its schema. |
| `pg_stat_statements must be loaded via "shared_preload_libraries"` | Do step a, and restart PostgreSQL. |

The [server guide](https://github.com/postgres1st/PGFWatchtower/blob/main/build/packages/pfw-airgap-INSTALL.md) and the
[client guide](https://github.com/postgres1st/PGFWatchtower/blob/main/build/packages/pfw-airgap-INSTALL-CLIENT.md) have more detail.

## 10. Known issues

See [KNOWN-ISSUES.md](https://github.com/postgres1st/pgf-uat-builds/releases/download/pgf-watchtower-3.9.0-rc1/KNOWN-ISSUES.md), which you
downloaded with the bundle. The 3.9.0-rc1 release notes also list
[known limitations](https://github.com/postgres1st/PGFWatchtower/blob/main/documentation/docs/release-notes/pfw-3.9.0-rc1.md#known-limitations).
