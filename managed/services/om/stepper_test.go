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

package om

import (
	"net/http"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/percona/pmm/managed/models"
)

func TestStepBootstrapTick(t *testing.T) {
	t.Run("does not poll om_bootstrap while OpenManager is off", func(t *testing.T) {
		db := storeTestDB(t)
		stub := newSEPStub(t, http.StatusOK, `{"items": [], "total": 0}`)
		svc := (&Service{db: db, l: logrus.WithField("test", t.Name())}).
			WithBootstrapSource(stub.server.URL, "test-token")

		svc.stepBootstrapTick(asService(t.Context()))

		assert.Empty(t, stub.calls)
	})

	t.Run("polls om_bootstrap while OpenManager is on", func(t *testing.T) {
		db := storeTestDB(t)
		_, err := models.UpdateSettings(db.Querier, &models.ChangeSettingsParams{EnableOM: new(true)})
		require.NoError(t, err)
		stub := newSEPStub(t, http.StatusOK, `{"items": [], "total": 0}`)
		svc := (&Service{db: db, l: logrus.WithField("test", t.Name())}).
			WithBootstrapSource(stub.server.URL, "test-token")

		svc.stepBootstrapTick(asService(t.Context()))

		assert.NotEmpty(t, stub.calls)
	})
}

func TestAdminUserCredentials(t *testing.T) {
	t.Run("supplies the administrator's credentials until the step has used them", func(t *testing.T) {
		db := storeTestDB(t)
		require.NoError(t, models.CreateOmBootstrapSecret(db.Querier, &models.OmBootstrapSecret{
			RunID:           "run-abc",
			MongoDBUsername: bootstrapMongoDBUsername,
			MongoDBPassword: "monitoring-secret",
			KeyFile:         "keyfile-content",
			AdminUsername:   "dba",
			AdminPassword:   "chosen-secret",
		}))
		run := `{"id": "run-abc", "status": "running", "install_method": "packages", "os": "ubuntu",
		  "mongodb_version": "7.0.8", "replica_set_name": "rs-test", "started_at": "2026-01-01T00:00:00Z", "hosts": [],
		  "run_steps": [{"name": "create_admin_user", "status": "succeeded", "attempt_count": 1},
		                {"name": "create_pmm_monitoring_user", "status": "running", "attempt_count": 1}]}`
		stub := newSEPStub(t, http.StatusOK, run)
		svc := (&Service{db: db, l: logrus.WithField("test", t.Name())}).
			WithBootstrapSource(stub.server.URL, "test-token")

		params, err := svc.paramsForStep(asService(t.Context()), "run-abc", createAdminUserStep)
		require.NoError(t, err)
		assert.Equal(t, map[string]string{"username": "dba", "password": "chosen-secret"}, params)

		svc.stepBootstrapRun(asService(t.Context()), "run-abc")

		secret, err := models.FindOmBootstrapSecretByRunID(db.Querier, "run-abc")
		require.NoError(t, err)
		assert.Empty(t, secret.AdminPassword)
		assert.Equal(t, "monitoring-secret", secret.MongoDBPassword, "the exporter still needs its own password")
		_, err = svc.paramsForStep(asService(t.Context()), "run-abc", createAdminUserStep)
		require.ErrorIs(t, err, errAdminPasswordGone)
	})

	t.Run("cancels a run whose administrator password is not stored", func(t *testing.T) {
		stub := newSEPStub(t, http.StatusOK, `{"id": "run-abc", "status": "running", "cancel_requested": true,
		  "install_method": "packages", "os": "ubuntu", "mongodb_version": "7.0.8", "replica_set_name": "rs-test",
		  "started_at": "2026-01-01T00:00:00Z", "hosts": [], "run_steps": []}`)
		svc := (&Service{db: storeTestDB(t), l: logrus.WithField("test", t.Name())}).
			WithBootstrapSource(stub.server.URL, "test-token")

		svc.dispatchRunStep(asService(t.Context()), &extensionsBootstrapRun{ID: "run-abc"}, createAdminUserStep)

		require.Len(t, stub.calls, 1)
		assert.Equal(t, "/api/apps/om_bootstrap/runs/run-abc:cancel", stub.calls[0].path)
	})
}

func TestAdvanceRunningRunRollbackReason(t *testing.T) {
	t.Parallel()

	t.Run("credits retry exhaustion over a cancellation requested after rollback was already needed", func(t *testing.T) {
		t.Parallel()

		stub := newSEPStub(t, http.StatusOK, `{}`)
		svc := (&Service{l: logrus.WithField("test", t.Name())}).
			WithBootstrapSource(stub.server.URL, "test-token")

		// node00 exhausted its retries and cancel was also requested. With no RollbackSteps, hostRollbackDone
		// reports every rollback finished, so the run is recorded as rolled back on this tick.
		run := &extensionsBootstrapRun{
			ID:              "run-abc",
			Status:          bootstrapRunRunning,
			CancelRequested: true,
			Hosts: []extensionsBootstrapHost{
				{
					Host: "node00",
					Steps: []extensionsBootstrapStep{
						{Name: "install_package", Status: bootstrapStepFailed, AttemptCount: bootstrapMaxAttempts},
					},
				},
			},
		}
		svc.advanceRunningRun(asService(t.Context()), run)

		require.Len(t, stub.calls, 1)
		assert.Equal(t, "/api/apps/om_bootstrap/runs/run-abc:finish", stub.calls[0].path)
		assert.JSONEq(t,
			`{"status": "rolled_back", "error": "install_package failed on node00 after 2 attempts; every host was rolled back"}`,
			stub.calls[0].body)
	})
}
