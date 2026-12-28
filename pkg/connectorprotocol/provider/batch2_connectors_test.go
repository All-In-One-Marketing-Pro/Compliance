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

func TestFreshdeskRegistration(t *testing.T) {
	t.Parallel()

	reg := freshdeskRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderFreshdesk}
	require.NoError(t, conn.SetSettings(&coredata.FreshdeskConnectorSettings{Domain: "Acme"}))

	probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://acme.freshdesk.com/api/v2/agents?per_page=1", probe)

	bad := &coredata.Connector{Provider: coredata.ConnectorProviderFreshdesk}
	require.NoError(t, bad.SetSettings(&coredata.FreshdeskConnectorSettings{Domain: "acme.freshdesk.com"}))

	_, err = reg.BuildProbeURL(bad, reg.Endpoints)
	require.Error(t, err)
}

func TestFreshserviceRegistration(t *testing.T) {
	t.Parallel()

	reg := freshserviceRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderFreshservice}
	require.NoError(t, conn.SetSettings(&coredata.FreshserviceConnectorSettings{Domain: "acme"}))

	probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://acme.freshservice.com/api/v2/agents?per_page=1", probe)
}

func TestKnowBe4Registration(t *testing.T) {
	t.Parallel()

	reg := knowBe4Registration()
	require.NoError(t, NewRegistry().Register(reg))

	t.Run("defaults to us", func(t *testing.T) {
		t.Parallel()

		conn := &coredata.Connector{Provider: coredata.ConnectorProviderKnowBe4}
		require.NoError(t, conn.SetSettings(&coredata.KnowBe4ConnectorSettings{}))

		probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
		require.NoError(t, err)
		assert.Equal(t, "https://us.api.knowbe4.com/v1/users?per_page=1", probe)
	})

	t.Run("eu region", func(t *testing.T) {
		t.Parallel()

		conn := &coredata.Connector{Provider: coredata.ConnectorProviderKnowBe4}
		require.NoError(t, conn.SetSettings(&coredata.KnowBe4ConnectorSettings{Region: "EU"}))

		probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
		require.NoError(t, err)
		assert.Equal(t, "https://eu.api.knowbe4.com/v1/users?per_page=1", probe)
	})

	t.Run("unknown region rejected", func(t *testing.T) {
		t.Parallel()

		conn := &coredata.Connector{Provider: coredata.ConnectorProviderKnowBe4}
		require.NoError(t, conn.SetSettings(&coredata.KnowBe4ConnectorSettings{Region: "mars"}))

		_, err := reg.BuildProbeURL(conn, reg.Endpoints)
		require.Error(t, err)
	})
}

func TestBuildkiteRegistration(t *testing.T) {
	t.Parallel()

	reg := buildkiteRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderBuildkite}
	require.NoError(t, conn.SetSettings(&coredata.BuildkiteConnectorSettings{Organization: "acme"}))

	probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://api.buildkite.com/v2/organizations/acme/members?per_page=1", probe)

	bad := &coredata.Connector{Provider: coredata.ConnectorProviderBuildkite}
	require.NoError(t, bad.SetSettings(&coredata.BuildkiteConnectorSettings{Organization: "acme/tokens"}))

	_, err = reg.BuildProbeURL(bad, reg.Endpoints)
	require.Error(t, err)
}

func TestTerraformCloudRegistration(t *testing.T) {
	t.Parallel()

	reg := terraformCloudRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderTerraformCloud}
	require.NoError(t, conn.SetSettings(&coredata.TerraformCloudConnectorSettings{Organization: "acme"}))

	probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://app.terraform.io/api/v2/organizations/acme/organization-memberships?page[size]=1", probe)

	bad := &coredata.Connector{Provider: coredata.ConnectorProviderTerraformCloud}
	require.NoError(t, bad.SetSettings(&coredata.TerraformCloudConnectorSettings{Organization: "acme?x=1"}))

	_, err = reg.BuildProbeURL(bad, reg.Endpoints)
	require.Error(t, err)
}
