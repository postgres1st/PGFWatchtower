// Copyright (C) 2023 Percona LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//  http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package management

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/alecthomas/kong"
	httptransport "github.com/go-openapi/runtime/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/percona/pmm/admin/commands"
	"github.com/percona/pmm/api/management/v1/json/client"
)

// updateTestResponse is a server response describing a MongoDB Service before and after an update.
const updateTestResponse = `{
	"before": {
		"service_id": "1b6b5e9c-1c3a-4e5f-9a3a-1c3a4e5f9a3a", "service_name": "mongodb_srv_1", "environment": "prod",
		"agents": [
			{"agent_type": "mongodb_exporter", "username": "admin", "is_password_set": true, "push_metrics": true,
			 "log_level": "LOG_LEVEL_WARN", "mongo_db_options": {"enable_all_collectors": true, "collections_limit": -1}},
			{"agent_type": "qan-mongodb-profiler-agent", "max_query_length": 2048}
		]
	},
	"after": {
		"service_id": "1b6b5e9c-1c3a-4e5f-9a3a-1c3a4e5f9a3a", "service_name": "mongodb_srv_1", "environment": "prod",
		"agents": [
			{"agent_type": "mongodb_exporter", "username": "admin", "is_password_set": true, "push_metrics": true,
			 "log_level": "LOG_LEVEL_WARN", "disabled_collectors": ["collstats"],
			 "mongo_db_options": {"enable_all_collectors": true, "collections_limit": 0}},
			{"agent_type": "qan-mongodb-profiler-agent", "max_query_length": 2048}
		]
	}
}`

// updateTestVars are the variables pmm-admin gives Kong, as far as the add and update commands use them.
var updateTestVars = kong.Vars{
	"hostname":                     "host",
	"metricsModesEnum":             "auto, push, pull",
	"mongoDbQuerySourcesEnum":      "profiler, mongolog, none",
	"mongoDbQuerySourceDefault":    "profiler",
	"mysqlQuerySourcesEnum":        "slowlog, perfschema, none",
	"mysqlQuerySourceDefault":      "slowlog",
	"externalDefaultServiceName":   "-external",
	"externalDefaultGroupExporter": "external",
	"stdin_password_help":          StdinPasswordHelp,
}

// TestListenPortIsRequiredByAddOnly checks that Kong requires --listen-port for add, before any client is set up,
// while update, which shares the other flags with add, can leave it out.
func TestListenPortIsRequiredByAddOnly(t *testing.T) {
	for _, cmd := range []any{&AddHAProxyCommand{}, &AddExternalCommand{}} {
		parser, err := kong.New(cmd, updateTestVars)
		require.NoError(t, err)
		_, err = parser.Parse(nil)
		require.EqualError(t, err, "missing flags: --listen-port=port", "%T", cmd)
	}

	for _, cmd := range []any{&UpdateHAProxyCommand{}, &UpdateExternalCommand{}} {
		parser, err := kong.New(cmd, updateTestVars)
		require.NoError(t, err)
		_, err = parser.Parse(nil)
		require.NoError(t, err, "%T", cmd)
	}
}

// updateRun is the request an update command sent and the result it returned.
type updateRun struct {
	path string
	body string
	res  commands.Result
}

// runUpdate parses the arguments like pmm-admin does and runs the command against a fake server.
func runUpdate(t *testing.T, cmd any, args ...string) (*updateRun, error) {
	t.Helper()

	return runUpdateWithResponse(t, updateTestResponse, cmd, args...)
}

// runUpdateWithResponse is runUpdate with a fake server that answers with the given response.
func runUpdateWithResponse(t *testing.T, response string, cmd any, args ...string) (*updateRun, error) {
	t.Helper()

	var path, body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		path = r.URL.Path

		b, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		body = string(b)

		w.Header().Set("Content-Type", "application/json")
		_, err = w.Write([]byte(response))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	serverURL, err := url.Parse(server.URL)
	require.NoError(t, err)
	originalClient := client.Default
	client.Default = client.New(httptransport.New(serverURL.Host, serverURL.Path, []string{serverURL.Scheme}), nil)
	t.Cleanup(func() { client.Default = originalClient })

	parser, err := kong.New(cmd, updateTestVars)
	require.NoError(t, err)

	ctx, err := parser.Parse(args)
	require.NoError(t, err)
	cmd.(interface{ SetTypedFlags(map[string]bool) }).SetTypedFlags(commands.TypedFlags(ctx))

	res, err := cmd.(interface {
		RunCmd() (commands.Result, error)
	}).RunCmd()

	return &updateRun{path: path, body: body, res: res}, err
}

func TestUpdatePostgreSQL(t *testing.T) {
	run, err := runUpdate(t, &UpdatePostgreSQLCommand{}, "postgresql_srv_1", "--query-source=pgstatements", "--database=app")
	require.NoError(t, err)
	assert.JSONEq(t, `{"postgresql": {
		"qan_postgresql_pgstatements_agent": true,
		"qan_postgresql_pgstatmonitor_agent": false,
		"database": "app"
	}}`, run.body)

	_, err = runUpdate(t, &UpdatePostgreSQLCommand{}, "postgresql_srv_1", "--query-source=pgstatement")
	require.EqualError(t, err, "--query-source must be one of: pgstatements, pgstatmonitor, none")
}

func TestUpdateExternal(t *testing.T) {
	run, err := runUpdate(t, &UpdateExternalCommand{},
		"--service-name=external_srv_1", "--listen-port=9105", "--metrics-path=metrics", "--group=exporters")
	require.NoError(t, err)
	assert.JSONEq(t, `{"external": {"listen_port": 9105, "metrics_path": "/metrics", "group": "exporters"}}`, run.body)

	_, err = runUpdate(t, &UpdateExternalServerlessCommand{}, "--external-name=external_srv_1", "--url=http://10.0.0.1:9100/metrics")
	require.EqualError(t, err, "--url cannot be changed by update; remove the Service and add it again")

	// The Services of this Node say nothing about a serverless one, so they must not pick it.
	_, err = runUpdate(t, &UpdateExternalServerlessCommand{}, "--group=exporters")
	require.EqualError(t, err, "an external-serverless Service runs on a Node of its own; pass --external-name or --service-id")

	run, err = runUpdate(t, &UpdateExternalServerlessCommand{}, "--service-id=1b6b5e9c-1c3a-4e5f-9a3a-1c3a4e5f9a3a", "--group=exporters")
	require.NoError(t, err)
	assert.Equal(t, "/v1/management/services/1b6b5e9c-1c3a-4e5f-9a3a-1c3a4e5f9a3a", run.path)
}

func TestUpdateHAProxy(t *testing.T) {
	run, err := runUpdate(t, &UpdateHAProxyCommand{}, "haproxy_srv_1", "--scheme=https", "--no-tls-skip-verify")
	require.NoError(t, err)
	assert.Equal(t, "/v1/management/services/haproxy_srv_1", run.path)
	assert.JSONEq(t, `{"haproxy": {"scheme": "https", "tls_skip_verify": false}}`, run.body)

	// HAProxy has no agent password, so one in the credentials file is neither sent nor reported.
	credentials := filepath.Join(t.TempDir(), "credentials.json")
	require.NoError(t, os.WriteFile(credentials, []byte(`{"password": "s3cret", "agentpassword": "agent"}`), 0o600))
	run, err = runUpdate(t, &UpdateHAProxyCommand{}, "haproxy_srv_1", "--credentials-source="+credentials)
	require.NoError(t, err)
	assert.JSONEq(t, `{"haproxy": {"password": "s3cret"}}`, run.body)
	assert.Contains(t, run.res.String(), "--password (new value)")
	assert.NotContains(t, run.res.String(), "--agent-password")
}

func TestSettingChangeString(t *testing.T) {
	for _, tc := range []struct {
		change settingChange
		want   string
	}{
		{settingChange{Flag: "--max-collections-limit", Before: "-1", After: "0"}, "--max-collections-limit=0 (was -1)"},
		{settingChange{Flag: "--disable-collectors", Before: "", After: "collstats"}, "--disable-collectors=collstats (was empty)"},
		{settingChange{Flag: "--disable-collectors", Before: "collstats", After: ""}, "--disable-collectors= (was collstats)"},
		{
			settingChange{Flag: "--enable-all-collectors", Before: "true", After: "false", isBool: true},
			"--no-enable-all-collectors (was --enable-all-collectors)",
		},
		{settingChange{Flag: "--tls", Before: "false", After: "true", isBool: true}, "--tls (was --no-tls)"},
		{settingChange{Flag: "--password", Before: secretValue, After: secretValue}, "--password (new value)"},
		{settingChange{Flag: "--tls-ca-file", After: updatedValue}, "--tls-ca-file (new value)"},
	} {
		assert.Equal(t, tc.want, tc.change.String())
	}
}
