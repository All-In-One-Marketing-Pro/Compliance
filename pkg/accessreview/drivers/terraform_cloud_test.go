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

package drivers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTerraformCloudDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v2/organizations/acme/organization-memberships", r.URL.Path)
		assert.Equal(t, "1", r.URL.Query().Get("page[number]"))
		assert.Equal(t, "100", r.URL.Query().Get("page[size]"))

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`{
			"data": [
				{"id":"ou-1","type":"organization-memberships","attributes":{"email":"heidi@acme.com","status":"active","username":"heidi"}},
				{"id":"ou-2","type":"organization-memberships","attributes":{"email":"ivan@acme.com","status":"invited","username":""}}
			],
			"meta": {"pagination": {"total-pages": 1, "current-page": 1}}
		}`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewTerraformCloudDriver(client, "https://app.terraform.io/api/v2", "acme").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 2)

	h := records[0]
	assert.Equal(t, "heidi@acme.com", h.Email)
	assert.Equal(t, "heidi", h.FullName)
	assert.Equal(t, "ou-1", h.ExternalID)
	require.NotNil(t, h.Active)
	assert.True(t, *h.Active)

	i := records[1]
	assert.Equal(t, "ivan@acme.com", i.FullName)
	require.NotNil(t, i.Active)
	assert.False(t, *i.Active)
}
