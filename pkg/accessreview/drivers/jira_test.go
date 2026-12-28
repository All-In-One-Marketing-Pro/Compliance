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
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJiraDriverPagination(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/rest/api/3/users/search", r.URL.Path)

		w.Header().Set("Content-Type", "application/json")

		if r.URL.Query().Get("startAt") == "50" {
			_, _ = w.Write([]byte(`[{"accountId":"acc-51","accountType":"atlassian","emailAddress":"carol@example.com","displayName":"Carol Jones","active":false}]`))

			return
		}

		assert.Equal(t, "0", r.URL.Query().Get("startAt"))
		assert.Equal(t, "50", r.URL.Query().Get("maxResults"))

		// A full page (50 entries) forces the driver to request the next one.
		body := "["
		for i := range 49 {
			if i > 0 {
				body += ","
			}

			n := strconv.Itoa(i)
			body += `{"accountId":"acc-` + n + `","accountType":"atlassian","emailAddress":"user` + n + `@example.com","displayName":"User ` + n + `","active":true}`
		}

		body += `,{"accountId":"app-1","accountType":"app","displayName":"Installed app","active":true}]`

		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewJiraDriver(client, "https://acme.atlassian.net").ListAccounts(context.Background())
	require.NoError(t, err)

	// 49 people from page one (the app account skipped) plus one from page two.
	require.Len(t, records, 50)

	r := records[0]
	assert.Equal(t, "user0@example.com", r.Email)
	assert.Equal(t, "User 0", r.FullName)
	assert.Equal(t, "acc-0", r.ExternalID)
	require.NotNil(t, r.Active)
	assert.True(t, *r.Active)

	last := records[49]
	assert.Equal(t, "carol@example.com", last.Email)
	require.NotNil(t, last.Active)
	assert.False(t, *last.Active)
}

func TestJiraDriverRejectsUnauthorized(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	_, err := NewJiraDriver(client, "https://acme.atlassian.net").ListAccounts(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "401")
}
