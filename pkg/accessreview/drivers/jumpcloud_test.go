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

func TestJumpCloudDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v2/users", r.URL.Path)
		assert.Equal(t, "100", r.URL.Query().Get("limit"))
		assert.Equal(t, "0", r.URL.Query().Get("skip"))

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`[
			{"_id":"u1","username":"alice","email":"alice@example.com","firstname":"Alice","lastname":"Smith","activated":true,"suspended":false,"accountLocked":false,"created":"2024-01-15T10:00:00.000Z"},
			{"_id":"u2","username":"bob","email":"","firstname":"Bob","lastname":"Jones","activated":true,"suspended":true,"accountLocked":false,"created":"2024-02-20T11:30:00Z"}
		]`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewJumpCloudDriver(client, "https://console.jumpcloud.com/api/v2").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 2)

	alice := records[0]
	assert.Equal(t, "alice@example.com", alice.Email)
	assert.Equal(t, "Alice Smith", alice.FullName)
	assert.Equal(t, "u1", alice.ExternalID)
	require.NotNil(t, alice.Active)
	assert.True(t, *alice.Active)
	require.NotNil(t, alice.CreatedAt)

	// A user with no email falls back to the username and suspended means inactive.
	bob := records[1]
	assert.Equal(t, "bob", bob.Email)
	assert.Equal(t, "Bob Jones", bob.FullName)
	require.NotNil(t, bob.Active)
	assert.False(t, *bob.Active)
}
