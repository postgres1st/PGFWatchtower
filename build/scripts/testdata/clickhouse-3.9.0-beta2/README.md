# ClickHouse files as shipped by pfw-server 3.9.0~beta2

`default-config.xml`, `low-memory-config.xml`, `default-users.xml` and `low-memory-users.xml`,
byte-for-byte from `/usr/share/pfw/clickhouse/` in `pfw-server-3.9.0~beta2-1.2612081408.31df6b0.el9.noarch.rpm`
(commit 31df6b0), the last release before the restricted `grafana` ClickHouse user.

`test-pfw-upgrade` lays these over the host before upgrading, so the upgrade starts from the
files a real beta2 install carries. They are fixtures: do not edit them, and do not
"refresh" them to a newer release -- the whole point is that they are old.

What differs from a current release (and so what the upgrade `%post` must bring forward):

- both configs: `settings_constraints_replace_previous=false`,
  `select_from_system_db_requires_grant=false`, no live `remote_url_allow_hosts`
- both users files: no `datasource` profile, no `grafana` user

Provenance (sha256):

```
6451a9ccd2edf2d74332043dc2699f9e6cb86f6e25eb796ec986a96643d34e44  default-config.xml
2ab48bc34ad88bade2e3f7acb6fd7287d94d3f3a4f2c01a815b410e21c66f488  low-memory-config.xml
dff70bef335b689af1f0ac1911d7bc65cab3dfc72f7e58cbf768d92c92eae578  default-users.xml
f0e4b165da9c292d3e58ce633b4292c68f16c4fe8085cb443559c891f98c8bc3  low-memory-users.xml
```

The users files carry the shipped credential constant; the test substitutes the host's
generated hash, as pfw-server's first-install `%post` does.
