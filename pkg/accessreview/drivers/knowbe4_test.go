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

func TestKnowBe4Driver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/users", r.URL.Path)
		assert.Equal(t, "500", r.URL.Query().Get("per_page"))
		assert.Equal(t, "1", r.URL.Query().Get("page"))

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`[
			{"id":101,"first_name":"Dana","last_name":"User","email":"dana@acme.com","job_title":"Sales","status":"active"},
			{"id":102,"first_name":"Eve","last_name":"Archived","email":"eve@acme.com","job_title":"","status":"archived"}
		]`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewKnowBe4Driver(client, "https://us.api.knowbe4.com/v1").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 2)

	d := records[0]
	assert.Equal(t, "dana@acme.com", d.Email)
	assert.Equal(t, "Dana User", d.FullName)
	assert.Equal(t, "101", d.ExternalID)
	require.NotNil(t, d.Active)
	assert.True(t, *d.Active)

	e := records[1]
	require.NotNil(t, e.Active)
	assert.False(t, *e.Active)
}

func TestKnowBe4DriverWrappedResponse(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`{"users":[{"id":1,"first_name":"A","last_name":"B","email":"a@b.com","status":"active"}]}`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewKnowBe4Driver(client, "https://eu.api.knowbe4.com/v1").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, "a@b.com", records[0].Email)
}
