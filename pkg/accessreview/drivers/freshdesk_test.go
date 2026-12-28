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

func TestFreshdeskDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v2/agents", r.URL.Path)
		assert.Equal(t, "100", r.URL.Query().Get("per_page"))
		assert.Equal(t, "1", r.URL.Query().Get("page"))

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`[
			{"id":1,"first_name":"Alice","last_name":"Support","email":"alice@acme.com","job_title":"Agent","active":true,"occasional":false,"created_at":"2024-03-01T10:00:00Z"},
			{"id":2,"first_name":"Bob","last_name":"Backup","email":"bob@acme.com","job_title":"","active":true,"occasional":true,"created_at":"2024-03-02T10:00:00Z"}
		]`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewFreshdeskDriver(client, "https://acme.freshdesk.com/api/v2").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 2)

	a := records[0]
	assert.Equal(t, "alice@acme.com", a.Email)
	assert.Equal(t, "Alice Support", a.FullName)
	assert.Equal(t, "Agent", a.JobTitle)
	assert.Equal(t, "1", a.ExternalID)
	require.NotNil(t, a.Active)
	assert.True(t, *a.Active)
	require.NotNil(t, a.CreatedAt)

	// Occasional agents do not have mailbox access, so they are not active.
	b := records[1]
	require.NotNil(t, b.Active)
	assert.False(t, *b.Active)
}
