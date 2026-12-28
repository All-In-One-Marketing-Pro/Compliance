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

func TestBambooHRDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/groups/acme/v1/employees/directory", r.URL.Path)

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`{
			"fields": [{"id":"displayName","type":"text","name":"Display Name"}],
			"employees": [
				{"id":"11","displayName":"Jane Doe","firstName":"Jane","lastName":"Doe","workEmail":"jane@acme.com","jobTitle":"Engineer","status":"Active"},
				{"id":"12","displayName":"","firstName":"Bob","lastName":"Roe","workEmail":"","email":"bob@acme.com","jobTitle":"","status":"Inactive"}
			]
		}`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewBambooHRDriver(client, "https://api.bamboohr.com/api/groups/acme/v1").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 2)

	jane := records[0]
	assert.Equal(t, "jane@acme.com", jane.Email)
	assert.Equal(t, "Jane Doe", jane.FullName)
	assert.Equal(t, "Engineer", jane.JobTitle)
	assert.Equal(t, "11", jane.ExternalID)
	require.NotNil(t, jane.Active)
	assert.True(t, *jane.Active)

	bob := records[1]
	assert.Equal(t, "bob@acme.com", bob.Email)
	assert.Equal(t, "Bob Roe", bob.FullName)
	require.NotNil(t, bob.Active)
	assert.False(t, *bob.Active)
}
