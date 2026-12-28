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

func TestAzureDevOpsRegistration(t *testing.T) {
	t.Parallel()

	reg := azureDevOpsRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderAzureDevOps}
	require.NoError(t, conn.SetSettings(&coredata.AzureDevOpsConnectorSettings{Organization: "acme"}))

	probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://dev.azure.com/acme/_apis/graph/users?api-version=7.1-preview.3", probe)

	bad := &coredata.Connector{Provider: coredata.ConnectorProviderAzureDevOps}
	require.NoError(t, bad.SetSettings(&coredata.AzureDevOpsConnectorSettings{Organization: "acme/ops"}))

	_, err = reg.BuildProbeURL(bad, reg.Endpoints)
	require.Error(t, err)
}

func TestHiBobRegistration(t *testing.T) {
	t.Parallel()

	reg := hiBobRegistration()
	require.NoError(t, NewRegistry().Register(reg))
	require.NotNil(t, reg.APIKey)
	assert.Equal(t, APIKeyAuthBasicUserPass, reg.APIKey.Auth.Mode)
	assert.Equal(t, "https://api.hibob.com/v1", reg.Endpoints.APIBase)
}

func TestSnykRegistration(t *testing.T) {
	t.Parallel()

	reg := snykRegistration()
	require.NoError(t, NewRegistry().Register(reg))
	assert.Equal(t, "https://api.snyk.io/v1/user/me", reg.Endpoints.Probe)
	require.NotNil(t, reg.APIKey)
	assert.Equal(t, APIKeyAuthScheme, reg.APIKey.Auth.Mode)
	assert.Equal(t, "token", reg.APIKey.Auth.Name)
}

func TestConfluenceRegistration(t *testing.T) {
	t.Parallel()

	reg := confluenceRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderConfluence}
	require.NoError(t, conn.SetSettings(&coredata.ConfluenceConnectorSettings{SiteURL: "https://acme.atlassian.net/"}))

	probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://acme.atlassian.net/wiki/rest/api/user/current", probe)

	id, name, err := reg.ResolveInitialAccount(conn)
	require.NoError(t, err)
	assert.Equal(t, "https://acme.atlassian.net", id)
	assert.Equal(t, "acme.atlassian.net", name)
}

func TestDeelRegistration(t *testing.T) {
	t.Parallel()

	reg := deelRegistration()
	require.NoError(t, NewRegistry().Register(reg))
	assert.Equal(t, "https://api.letsdeel.com/rest/v2", reg.Endpoints.APIBase)
	assert.Equal(t, "https://api.letsdeel.com/rest/v2/people?limit=1", reg.Endpoints.Probe)
}

func TestPipedriveRegistration(t *testing.T) {
	t.Parallel()

	reg := pipedriveRegistration()
	require.NoError(t, NewRegistry().Register(reg))
	require.NotNil(t, reg.APIKey)
	assert.Equal(t, APIKeyAuthHeader, reg.APIKey.Auth.Mode)
	assert.Equal(t, "x-api-token", reg.APIKey.Auth.Name)
}

func TestOneLoginRegistration(t *testing.T) {
	t.Parallel()

	reg := oneLoginRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	t.Run("defaults to us", func(t *testing.T) {
		t.Parallel()

		conn := &coredata.Connector{Provider: coredata.ConnectorProviderOneLogin}
		require.NoError(t, conn.SetSettings(&coredata.OneLoginConnectorSettings{}))

		probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
		require.NoError(t, err)
		assert.Equal(t, "https://api.us.onelogin.com/api/2/users?limit=1", probe)

		tokenURL, err := reg.ClientCredentials.TokenURL(conn)
		require.NoError(t, err)
		assert.Equal(t, "https://api.us.onelogin.com/auth/oauth2/v2/token", tokenURL)
	})

	t.Run("eu region", func(t *testing.T) {
		t.Parallel()

		conn := &coredata.Connector{Provider: coredata.ConnectorProviderOneLogin}
		require.NoError(t, conn.SetSettings(&coredata.OneLoginConnectorSettings{Region: "EU"}))

		probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
		require.NoError(t, err)
		assert.Equal(t, "https://api.eu.onelogin.com/api/2/users?limit=1", probe)
	})

	t.Run("unknown region rejected", func(t *testing.T) {
		t.Parallel()

		conn := &coredata.Connector{Provider: coredata.ConnectorProviderOneLogin}
		require.NoError(t, conn.SetSettings(&coredata.OneLoginConnectorSettings{Region: "mars"}))

		_, err := reg.BuildProbeURL(conn, reg.Endpoints)
		require.Error(t, err)
	})
}

func TestSplunkRegistration(t *testing.T) {
	t.Parallel()

	reg := splunkRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderSplunk}
	require.NoError(t, conn.SetSettings(&coredata.SplunkConnectorSettings{BaseURL: "https://splunk.acme.com:8089/"}))

	probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://splunk.acme.com:8089/services/authentication/users?output=json&count=1", probe)
}

func TestQualysRegistration(t *testing.T) {
	t.Parallel()

	reg := qualysRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderQualys}
	require.NoError(t, conn.SetSettings(&coredata.QualysConnectorSettings{BaseURL: "https://qualysapi.qualys.ca/"}))

	baseURL, err := qualysBaseURL(conn)
	require.NoError(t, err)
	assert.Equal(t, "https://qualysapi.qualys.ca", baseURL)
}
