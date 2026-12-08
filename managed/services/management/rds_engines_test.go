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

package management

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSupportedRDSEngines(t *testing.T) {
	t.Parallel()

	// With the shipped PostgreSQL-only allowlist only PostgreSQL engines are discovered.
	// This test fails if the allowlist is widened by default, which is the point.
	t.Run("default discovers PostgreSQL engines only", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, []string{"aurora-postgresql", "postgres"}, supportedRDSEngines())
	})

	t.Run("every engine maps to a known service type", func(t *testing.T) {
		t.Parallel()

		for name, family := range rdsEngines {
			_, ok := rdsEngineServiceTypes[family]
			assert.True(t, ok, "engine %q has no service type", name)
		}
	})
}
