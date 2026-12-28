// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package provider

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.probo.inc/probo/pkg/coredata"
)

func TestBambooHRRegistration(t *testing.T) {
	t.Parallel()

	reg := bambooHRRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderBambooHR}
	require.NoError(t, conn.SetSettings(&coredata.BambooHRConnectorSettings{CompanyDomain: "Acme"}))

	probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://api.bamboohr.com/api/groups/acme/v1/employees/directory", probe)

	id, name, err := reg.ResolveInitialAccount(conn)
	require.NoError(t, err)
	assert.Equal(t, "Acme", id)
	assert.Equal(t, "Acme", name)

	t.Run("domain must be a subdomain label", func(t *testing.T) {
		t.Parallel()

		for _, domain := range []string{"", "acme.bamboohr.com", "acme/path", "acme evil", "acme?x=1"} {
			bad := &coredata.Connector{Provider: coredata.ConnectorProviderBambooHR}
			require.NoError(t, bad.SetSettings(&coredata.BambooHRConnectorSettings{CompanyDomain: domain}))

			_, err := reg.BuildProbeURL(bad, reg.Endpoints)
			assert.Error(t, err, "domain %q must be rejected", domain)
		}
	})
}
