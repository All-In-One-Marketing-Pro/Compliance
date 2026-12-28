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

func TestJiraRegistration(t *testing.T) {
	t.Parallel()

	reg := jiraRegistration()
	require.NoError(t, NewRegistry().Register(reg))

	conn := &coredata.Connector{Provider: coredata.ConnectorProviderJira}
	require.NoError(t, conn.SetSettings(&coredata.JiraConnectorSettings{SiteURL: "https://acme.atlassian.net/"}))

	probe, err := reg.BuildProbeURL(conn, reg.Endpoints)
	require.NoError(t, err)
	assert.Equal(t, "https://acme.atlassian.net/rest/api/3/myself", probe)

	id, name, err := reg.ResolveInitialAccount(conn)
	require.NoError(t, err)
	assert.Equal(t, "https://acme.atlassian.net", id)
	assert.Equal(t, "acme.atlassian.net", name)

	t.Run("missing site url", func(t *testing.T) {
		t.Parallel()

		empty := &coredata.Connector{Provider: coredata.ConnectorProviderJira}
		require.NoError(t, empty.SetSettings(&coredata.JiraConnectorSettings{}))

		_, err := reg.BuildProbeURL(empty, reg.Endpoints)
		require.Error(t, err)
	})

	t.Run("non http site url", func(t *testing.T) {
		t.Parallel()

		bad := &coredata.Connector{Provider: coredata.ConnectorProviderJira}
		require.NoError(t, bad.SetSettings(&coredata.JiraConnectorSettings{SiteURL: "ftp://acme.atlassian.net"}))

		_, err := reg.BuildProbeURL(bad, reg.Endpoints)
		require.Error(t, err)
	})

	t.Run("basic user pass auth", func(t *testing.T) {
		t.Parallel()

		require.NotNil(t, reg.APIKey)
		assert.Equal(t, APIKeyAuthBasicUserPass, reg.APIKey.Auth.Mode)
	})
}
