// Copyright (C) 2023 Percona LLC
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package checks

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/percona/pmm/managed/pi/check"
	"github.com/percona/pmm/managed/pi/starlark"
)

type finding struct {
	Severity string
	Summary  string
	Labels   map[string]string
}

func findings(results []check.Result) []finding {
	out := make([]finding, 0, len(results))
	for _, r := range results {
		f := finding{Severity: r.Severity.String(), Summary: r.Summary}
		if len(r.Labels) > 0 {
			f.Labels = r.Labels
		}

		out = append(out, f)
	}

	return out
}

func loadBuiltinCheck(t *testing.T, name string) check.Check {
	t.Helper()

	b, err := os.ReadFile(filepath.Join("..", "..", "data", "checks", name+".yml"))
	require.NoError(t, err)

	parsed, err := check.ParseChecks(bytes.NewReader(b), &check.ParseParams{
		DisallowUnknownFields: true,
		DisallowInvalidChecks: true,
	})
	require.NoError(t, err)
	require.Len(t, parsed, 1)

	return parsed[0]
}

// eolDateRE matches a quoted date of an EOL table, such as "2026-04-30".
var eolDateRE = regexp.MustCompile(`"(\d{4}-\d{2}-\d{2})"`)

var tableEntryRE = regexp.MustCompile(`^\s*"([^"]+)":\s*"?([^",\s]+)"?,`)

// scriptTable returns the "key": value entries of the dict literal that opens on the script line containing start.
// It lets tests follow tables that change with each release, instead of pinning their values.
func scriptTable(t *testing.T, name, start string) map[string]string {
	t.Helper()

	script := loadBuiltinCheck(t, name).Script
	i := strings.Index(script, start)
	require.NotEqual(t, -1, i, "%s: %q not found", name, start)

	table := make(map[string]string)
	for _, line := range strings.Split(script[i+len(start):], "\n")[1:] {
		if strings.HasPrefix(strings.TrimSpace(line), "}") {
			break
		}

		m := tableEntryRE.FindStringSubmatch(line)
		require.NotNil(t, m, "%s: unexpected line %q in %q", name, line, start)
		table[m[1]] = m[2]
	}
	require.NotEmpty(t, table, "%s: %q is empty", name, start)

	return table
}

// latestSeries returns the newest "major" or "major.minor" key of a version table.
func latestSeries(t *testing.T, table map[string]string) string {
	t.Helper()

	var latest string
	var latestKey [2]int
	for k := range table {
		var key [2]int
		for i, part := range strings.SplitN(k, ".", 2) {
			n, err := strconv.Atoi(part)
			require.NoError(t, err, k)
			key[i] = n
		}

		if latest == "" || key[0] > latestKey[0] || (key[0] == latestKey[0] && key[1] > latestKey[1]) {
			latest, latestKey = k, key
		}
	}

	return latest
}

func tableInt(t *testing.T, table map[string]string, key string) int {
	t.Helper()

	n, err := strconv.Atoi(table[key])
	require.NoError(t, err, "%s: %q", key, table[key])

	return n
}

// pgVersion formats a server_version_num of PostgreSQL 10 or later, such as 170011, as 17.11.
func pgVersion(num int) string {
	return fmt.Sprintf("%d.%d", num/10000, num%100)
}

// runBuiltinCheck runs a built-in check script the way pmm-managed-starlark does, with the clock fixed to noon UTC of today.
func runBuiltinCheck(t *testing.T, name, today string, docs ...[]map[string]any) []check.Result {
	t.Helper()

	c := loadBuiltinCheck(t, name)

	day, err := time.Parse("2006-01-02", today)
	require.NoError(t, err)
	fixed := day.Add(12 * time.Hour)

	funcs, err := GetFuncsForVersion(c.Version)
	require.NoError(t, err)

	env, err := starlark.NewEnv(name, c.Script, funcs)
	require.NoError(t, err)

	input := make([]any, len(docs))
	for i, d := range docs {
		input[i] = d
	}

	results, err := env.Run(name, input, additionalContext(func() time.Time { return fixed }), t.Log)
	require.NoError(t, err)

	return results
}

// eolFinding builds the EOL finding of the version checks: product is the name used in the summary.
func eolFinding(product, severity, current, series, eolDate string) finding {
	summary := product + " " + series + " reached end of life"
	if severity == "warning" {
		summary = product + " " + series + " reaches end of life on " + eolDate
	}

	return finding{
		Severity: severity,
		Summary:  summary,
		Labels:   map[string]string{"current": current, "series": series, "eol_date": eolDate},
	}
}

func pgEOL(product, severity, current, series, eolDate string) finding {
	return eolFinding(product, severity, current, series, eolDate)
}

// newerPG builds the postgresql_version_check newer-version finding.
func newerPG(product, current, latest string) finding {
	return finding{
		Severity: "warning",
		Summary:  "Newer version of " + product + " is available",
		Labels:   map[string]string{"current": current, "latest": latest},
	}
}

func pgVersionRows(serverVersionNum int) []map[string]any {
	return []map[string]any{{
		"setting": strconv.Itoa(serverVersionNum),
		"major":   int64(serverVersionNum / 10000),
	}}
}

// pgServerVersionRows adds the server_version setting, which Percona builds tag with their product name.
func pgServerVersionRows(serverVersionNum int, serverVersion string) []map[string]any {
	rows := pgVersionRows(serverVersionNum)
	rows[0]["server_version"] = serverVersion

	return rows
}

func TestBuiltinVersionChecks(t *testing.T) {
	const today = "2026-11-12"

	// These tables change with each patch release, so the cases below read their values instead of pinning them.
	pgLatest := scriptTable(t, "postgresql_version_check", "latest_versions = {")
	pgExpires := scriptTable(t, "postgresql_version_check", "version_expires = {")
	pgLatestSeries := latestSeries(t, pgLatest)

	for _, tc := range []struct {
		name  string
		check string
		today string
		docs  [][]map[string]any
		want  []finding
		// descContains lists substrings that every finding's description must contain.
		descContains []string
		// descExcludes lists substrings that no finding's description may contain.
		descExcludes []string
	}{
		{
			name:         "postgresql_version_check 130005 past EOL gives only the EOL error",
			check:        "postgresql_version_check",
			today:        today,
			docs:         [][]map[string]any{pgVersionRows(130005)},
			want:         []finding{pgEOL("PostgreSQL", "error", "13.5", "13", "2025-11-13")},
			descContains: []string{"2025-11-13", "supported major version", "Lifecycle policy: https://www.postgresql.org/support/versioning/."},
			descExcludes: []string{pgVersion(tableInt(t, pgLatest, "13")), "newer minor version", "can include security fixes", "Release notes"},
		},
		{
			name:  "postgresql_version_check 110022 past EOL",
			check: "postgresql_version_check",
			today: today,
			docs:  [][]map[string]any{pgVersionRows(110022)},
			want:  []finding{pgEOL("PostgreSQL", "error", "11.22", "11", "2023-11-09")},
		},
		{
			name:  "postgresql_version_check 120022 past EOL",
			check: "postgresql_version_check",
			today: today,
			docs:  [][]map[string]any{pgVersionRows(120022)},
			want:  []finding{pgEOL("PostgreSQL", "error", "12.22", "12", "2024-11-21")},
		},
		{
			name:  "postgresql_version_check 100023 past EOL",
			check: "postgresql_version_check",
			today: today,
			docs:  [][]map[string]any{pgVersionRows(100023)},
			want:  []finding{pgEOL("PostgreSQL", "error", "10.23", "10", "2022-11-10")},
		},
		{
			name:  "postgresql_version_check 90624 past EOL",
			check: "postgresql_version_check",
			today: today,
			docs:  [][]map[string]any{pgVersionRows(90624)},
			want:  []finding{pgEOL("PostgreSQL", "error", "9.6.24", "9.6", "2021-11-11")},
		},
		{
			name:  "postgresql_version_check 140024 day before EOL",
			check: "postgresql_version_check",
			today: "2026-11-11",
			docs:  [][]map[string]any{pgVersionRows(140024)},
			want:  []finding{pgEOL("PostgreSQL", "warning", "14.24", "14", "2026-11-12")},
		},
		{
			name:  "postgresql_version_check 140024 day after EOL",
			check: "postgresql_version_check",
			today: "2026-11-13",
			docs:  [][]map[string]any{pgVersionRows(140024)},
			want:  []finding{pgEOL("PostgreSQL", "error", "14.24", "14", "2026-11-12")},
		},
		{
			name:         "postgresql_version_check 170005",
			check:        "postgresql_version_check",
			today:        today,
			docs:         [][]map[string]any{pgVersionRows(170005)},
			want:         []finding{newerPG("PostgreSQL", "17.5", pgVersion(tableInt(t, pgLatest, "17")))},
			descContains: []string{"Current version is 17.5, the latest release of PostgreSQL 17 is " + pgVersion(tableInt(t, pgLatest, "17")) + ". A newer major version, " + pgLatestSeries + ", is also available.", "PostgreSQL 17 reaches end of life on " + pgExpires["17"], "Release notes: https://www.postgresql.org/docs/release/" + pgVersion(tableInt(t, pgLatest, "17")) + "/.", "security fixes", "https://www.postgresql.org/support/security/"},
			descExcludes: []string{"Upgrade one major version"},
		},
		{
			name:         "postgresql_version_check 170005 on EOL day",
			check:        "postgresql_version_check",
			today:        pgExpires["17"],
			docs:         [][]map[string]any{pgVersionRows(170005)},
			want:         []finding{pgEOL("PostgreSQL", "warning", "17.5", "17", pgExpires["17"])},
			descContains: []string{"latest release of this major version, " + pgVersion(tableInt(t, pgLatest, "17")) + ". Release notes: https://www.postgresql.org/docs/release/" + pgVersion(tableInt(t, pgLatest, "17")) + "/.", "Lifecycle policy: https://www.postgresql.org/support/versioning/.", "security fixes"},
		},
		{
			name:         "postgresql_version_check latest 17 on EOL day",
			check:        "postgresql_version_check",
			today:        pgExpires["17"],
			docs:         [][]map[string]any{pgVersionRows(tableInt(t, pgLatest, "17"))},
			want:         []finding{pgEOL("PostgreSQL", "warning", pgVersion(tableInt(t, pgLatest, "17")), "17", pgExpires["17"])},
			descExcludes: []string{"latest release of this major version", "can include security fixes"},
		},
		{
			name:         "postgresql_version_check 170005 day after EOL",
			check:        "postgresql_version_check",
			today:        "2029-11-09",
			docs:         [][]map[string]any{pgVersionRows(170005)},
			want:         []finding{pgEOL("PostgreSQL", "error", "17.5", "17", "2029-11-08")},
			descExcludes: []string{pgVersion(tableInt(t, pgLatest, "17"))},
		},
		{
			name:         "postgresql_version_check latest 16",
			check:        "postgresql_version_check",
			today:        today,
			docs:         [][]map[string]any{pgVersionRows(tableInt(t, pgLatest, "16"))},
			want:         []finding{newerPG("PostgreSQL", pgVersion(tableInt(t, pgLatest, "16")), pgVersion(tableInt(t, pgLatest, pgLatestSeries)))},
			descContains: []string{"the latest release of PostgreSQL 16. A newer major version, " + pgLatestSeries + ", is available.", "PostgreSQL 16 reaches end of life on " + pgExpires["16"], "Release notes: https://www.postgresql.org/docs/release/" + pgVersion(tableInt(t, pgLatest, pgLatestSeries)) + "/."},
			descExcludes: []string{"security fixes"},
		},
		{
			name:         "postgresql_version_check community 170005 with a distribution suffix",
			check:        "postgresql_version_check",
			today:        today,
			docs:         [][]map[string]any{pgServerVersionRows(170005, "17.5 (Debian 17.5-1.pgdg120+1)")},
			want:         []finding{newerPG("PostgreSQL", "17.5", pgVersion(tableInt(t, pgLatest, "17")))},
			descContains: []string{"Release notes: https://www.postgresql.org/docs/release/" + pgVersion(tableInt(t, pgLatest, "17")) + "/."},
		},
		{
			name:         "postgresql_version_check Percona Server for PostgreSQL 170005",
			check:        "postgresql_version_check",
			today:        today,
			docs:         [][]map[string]any{pgServerVersionRows(170005, "17.5 - Percona Server for PostgreSQL 17.5.1")},
			want:         []finding{newerPG("Percona Distribution for PostgreSQL", "17.5", pgVersion(tableInt(t, pgLatest, "17")))},
			descContains: []string{"Current version is 17.5, the latest release of Percona Distribution for PostgreSQL 17 is " + pgVersion(tableInt(t, pgLatest, "17")) + ".", "Percona Distribution for PostgreSQL 17 reaches end of life on " + pgExpires["17"], "Release notes: https://docs.percona.com/postgresql/17/release-notes/release-notes.html.", "https://www.postgresql.org/support/security/"},
			descExcludes: []string{"https://www.postgresql.org/docs/release/"},
		},
		{
			name:         "postgresql_version_check Percona Distribution 130005 past EOL",
			check:        "postgresql_version_check",
			today:        today,
			docs:         [][]map[string]any{pgServerVersionRows(130005, "13.5 - Percona Distribution")},
			want:         []finding{pgEOL("Percona Distribution for PostgreSQL", "error", "13.5", "13", "2025-11-13")},
			descContains: []string{"Lifecycle policy: https://www.percona.com/release-lifecycle-of-percona-software-for-postgresql/."},
			descExcludes: []string{"https://www.postgresql.org/support/versioning/"},
		},
		{
			name:         "postgresql_version_check Percona Distribution 150005 on EOL day",
			check:        "postgresql_version_check",
			today:        pgExpires["15"],
			docs:         [][]map[string]any{pgServerVersionRows(150005, "15.5 - Percona Distribution")},
			want:         []finding{pgEOL("Percona Distribution for PostgreSQL", "warning", "15.5", "15", pgExpires["15"])},
			descContains: []string{"Release notes: https://docs.percona.com/postgresql/15/release-notes.html.", "Lifecycle policy: https://www.percona.com/release-lifecycle-of-percona-software-for-postgresql/."},
		},
		{
			name:         "postgresql_version_check latest Percona Distribution 16",
			check:        "postgresql_version_check",
			today:        today,
			docs:         [][]map[string]any{pgServerVersionRows(tableInt(t, pgLatest, "16"), pgVersion(tableInt(t, pgLatest, "16"))+" - Percona Distribution")},
			want:         []finding{newerPG("Percona Distribution for PostgreSQL", pgVersion(tableInt(t, pgLatest, "16")), pgVersion(tableInt(t, pgLatest, pgLatestSeries)))},
			descContains: []string{"Release notes: https://docs.percona.com/postgresql/" + pgLatestSeries + "/"},
		},
		{
			name:  "postgresql_wal_retention_check without wal_keep",
			check: "postgresql_wal_retention_check",
			today: today,
			docs: [][]map[string]any{{{
				"version": "120022", "name": "wal_segment_size", "setting": "16777216", "unit": "B", "multiplyer": int64(1), //nolint:misspell
				"bytes": int64(16777216), "pg_size_pretty": "16 MB", "wal_cnt": int64(1), "wal_keep": nil,
				"space_used": int64(16777216), "pretty_space_used": "16 MB", "potential_space_used": nil,
			}}},
			want: []finding{{Severity: "warning", Summary: "WAL retention check"}},
		},
		{
			// The row PostgreSQL 9.6.24 returns: it has no pg_ls_waldir(), so wal_cnt is NULL.
			name:  "postgresql_wal_retention_check 90624 without WAL count",
			check: "postgresql_wal_retention_check",
			today: today,
			docs: [][]map[string]any{{{
				"version": "90624", "name": "wal_segment_size", "setting": "2048", "unit": "8kB", "multiplyer": int64(8192), //nolint:misspell
				"bytes": int64(16777216), "pg_size_pretty": "16 MB", "wal_cnt": nil, "wal_keep": int64(0),
				"space_used": nil, "pretty_space_used": nil, "potential_space_used": "0",
			}}},
			want:         []finding{{Severity: "warning", Summary: "WAL retention check needs PostgreSQL 10 or later"}},
			descContains: []string{"PostgreSQL 9.6 reached end of life"},
		},
		{
			name:  "postgresql_version_check 80423 older than 9.0",
			check: "postgresql_version_check",
			today: today,
			docs:  [][]map[string]any{pgVersionRows(80423)},
			want:  []finding{},
		},
		{
			name:  "postgresql_version_check latest of the latest major",
			check: "postgresql_version_check",
			today: today,
			docs:  [][]map[string]any{pgVersionRows(tableInt(t, pgLatest, pgLatestSeries))},
			want:  []finding{},
		},
		{
			name:  "postgresql_version_check 990000 not in tables",
			check: "postgresql_version_check",
			today: today,
			docs:  [][]map[string]any{pgVersionRows(990000)},
			want:  []finding{},
		},
		{
			name:  "postgresql_version_check no rows",
			check: "postgresql_version_check",
			today: today,
			docs:  [][]map[string]any{{}},
			want:  []finding{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			results := runBuiltinCheck(t, tc.check, tc.today, tc.docs...)
			assert.Equal(t, tc.want, findings(results))

			for _, r := range results {
				for _, sub := range tc.descContains {
					assert.Contains(t, r.Description, sub)
				}

				for _, sub := range tc.descExcludes {
					assert.NotContains(t, r.Description, sub)
				}
			}
		})
	}
}

// TestLatestVersionTables checks that every latest version belongs to the series that keys it, such as 80313 under "8.3".
func TestLatestVersionTables(t *testing.T) {
	for series, v := range scriptTable(t, "postgresql_version_check", "latest_versions = {") {
		num := tableInt(t, map[string]string{series: v}, series)
		got := strconv.Itoa(num / 10000)
		if num < 100000 {
			got = fmt.Sprintf("%d.%d", num/10000, num/100%100)
		}
		assert.Equal(t, series, got, "postgresql_version_check %s: %s", series, v)
	}
}

func TestEOLDates(t *testing.T) {
	for _, name := range []string{"postgresql_version_check"} {
		dates := eolDateRE.FindAllStringSubmatch(loadBuiltinCheck(t, name).Script, -1)
		require.NotEmpty(t, dates, name)
		for _, m := range dates {
			_, err := time.Parse("2006-01-02", m[1])
			assert.NoError(t, err, "%s: %s", name, m[1])
		}
	}
}

func TestRetiredChecks(t *testing.T) {
	for _, name := range []string{
		"mongodb_unsupported_version",
		"mongodb_cve_version",
		"postgresql_unsupported_check",
		"postgresql_cve_check",
		"mysql_version_eol_57",
		"mongodb_EOL",
		"mysql_unsupported_version_check",
		"postgresql_eol_check",
	} {
		_, err := os.Stat(filepath.Join("..", "..", "data", "checks", name+".yml"))
		assert.ErrorIs(t, err, os.ErrNotExist, name)
	}
}
