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

func TestBatch4APIKeyProviders(t *testing.T) {
	t.Parallel()

	cases := []struct {
		provider coredata.ConnectorProvider
		mode     APIKeyAuthMode
		name     string
		extras   []string
	}{
		{provider: coredata.ConnectorProviderGitLab, mode: APIKeyAuthBearer, extras: []string{"groupId"}},
		{provider: coredata.ConnectorProviderZendesk, mode: APIKeyAuthBasicUserPass, extras: []string{"subdomain"}},
		{provider: coredata.ConnectorProviderAsana, mode: APIKeyAuthBearer, extras: []string{"workspaceGid"}},
		{provider: coredata.ConnectorProviderClickUp, mode: APIKeyAuthHeader, name: "Authorization", extras: []string{"teamId"}},
		{provider: coredata.ConnectorProviderMonday, mode: APIKeyAuthHeader, name: "Authorization"},
		{provider: coredata.ConnectorProviderLinear, mode: APIKeyAuthHeader, name: "Authorization"},
		{provider: coredata.ConnectorProviderVercel, mode: APIKeyAuthBearer, extras: []string{"teamId"}},
		{provider: coredata.ConnectorProviderNetlify, mode: APIKeyAuthBearer, extras: []string{"accountSlug"}},
		{provider: coredata.ConnectorProviderAzureDevOps, mode: APIKeyAuthBasicUserPass, extras: []string{"organization"}},
		{provider: coredata.ConnectorProviderConfluence, mode: APIKeyAuthBasicUserPass, extras: []string{"siteUrl"}},
		{provider: coredata.ConnectorProviderSplunk, mode: APIKeyAuthBearer, extras: []string{"baseUrl"}},
		{provider: coredata.ConnectorProviderQualys, mode: APIKeyAuthBasicUserPass, extras: []string{"baseUrl"}},
	}

	r := NewBuiltinRegistry()

	for _, tc := range cases {
		t.Run(string(tc.provider), func(t *testing.T) {
			t.Parallel()

			reg, ok := r.Get(tc.provider)
			require.True(t, ok, "provider %q must be registered", tc.provider)
			require.True(t, reg.SupportsAPIKey(), "provider %q must offer the API-key path", tc.provider)
			assert.Equal(t, tc.mode, reg.APIKey.Auth.Mode)
			assert.Equal(t, tc.name, reg.APIKey.Auth.Name)

			var keys []string
			for _, s := range reg.APIKeyExtraSettings() {
				keys = append(keys, s.Key)
			}
			assert.ElementsMatch(t, tc.extras, keys)
		})
	}
}
