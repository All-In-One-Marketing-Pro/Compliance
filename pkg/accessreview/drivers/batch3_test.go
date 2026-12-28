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

func TestHiBobDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/people/search", r.URL.Path)

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`{"employees":[` +
			`{"/root/id":"101","/root/email":"ada@acme.com","/root/firstName":"Ada","/root/lastName":"Lovelace","/root/displayName":"Ada Lovelace","/internal/status":"Active"},` +
			`{"/root/id":"102","root":{"email":"bob@acme.com","firstName":"Bob","lastName":"Roe"},"/root/displayName":"Bob Roe","/internal/status":"Inactive"}` +
			`]}`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewHiBobDriver(client, "https://api.hibob.com/v1").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 2)

	ada := records[0]
	assert.Equal(t, "ada@acme.com", ada.Email)
	assert.Equal(t, "Ada Lovelace", ada.FullName)
	assert.Equal(t, "101", ada.ExternalID)
	require.NotNil(t, ada.Active)
	assert.True(t, *ada.Active)

	bob := records[1]
	assert.Equal(t, "bob@acme.com", bob.Email)
	assert.Equal(t, "Bob Roe", bob.FullName)
	require.NotNil(t, bob.Active)
	assert.False(t, *bob.Active)
}

func TestAzureDevOpsDriverPagination(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/org/_apis/graph/users", r.URL.Path)
		assert.Equal(t, "7.1-preview.3", r.URL.Query().Get("api-version"))

		w.Header().Set("Content-Type", "application/json")

		if r.URL.Query().Get("continuationToken") == "tok-1" {
			_, _ = w.Write([]byte(`{"value":[{"descriptor":"d2","displayName":"Second User","principalName":"second@acme.com"}]}`))

			return
		}

		w.Header().Set("x-ms-continuation-token", "tok-1")
		_, _ = w.Write([]byte(`{"value":[{"descriptor":"d1","displayName":"First User","principalName":"first@acme.com"}]}`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewAzureDevOpsDriver(client, "https://dev.azure.com/org/_apis").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 2)
	assert.Equal(t, "first@acme.com", records[0].Email)
	assert.Equal(t, "d1", records[0].ExternalID)
	assert.Equal(t, "second@acme.com", records[1].Email)
}

func TestSnykDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/v1/orgs":
			_, _ = w.Write([]byte(`{"orgs":[{"id":"o1","groupId":"g1"},{"id":"o2","groupId":"g1"},{"id":"o3","groupId":"g2"}]}`))
		case "/v1/group/g1/members":
			_, _ = w.Write([]byte(`[{"id":"u1","name":"Member One","username":"one","email":"one@acme.com","groupRole":"GROUP_ADMIN"},{"id":"u2","name":"Member Two","username":"two@acme.com","email":null,"groupRole":"GROUP_MEMBER"}]`))
		case "/v1/group/g2/members":
			_, _ = w.Write([]byte(`[{"id":"u3","name":"Member Three","username":"three","email":"three@acme.com","groupRole":""}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewSnykDriver(client, "https://api.snyk.io").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 3)

	one := records[0]
	assert.Equal(t, "one@acme.com", one.Email)
	assert.Equal(t, "u1", one.ExternalID)
	assert.Equal(t, []string{"GROUP_ADMIN"}, one.Roles)

	// Email is null for service accounts, so the username is the fallback.
	two := records[1]
	assert.Equal(t, "two@acme.com", two.Email)
}

func TestConfluenceDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/wiki/rest/api/group":
			_, _ = w.Write([]byte(`[{"id":"g1","name":"confluence-users"},{"id":"g2","name":"site-admins"}]`))
		case "/wiki/rest/api/group/g1/membersByGroupId":
			_, _ = w.Write([]byte(`{"results":[{"accountId":"a1","displayName":"Alice","email":"alice@acme.com"},{"accountId":"a1","displayName":"Alice","email":"alice@acme.com"}]}`))
		case "/wiki/rest/api/group/g2/membersByGroupId":
			_, _ = w.Write([]byte(`{"results":[{"accountId":"a2","displayName":"Bob","publicName":"Bob Public","email":""}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewConfluenceDriver(client, "https://acme.atlassian.net").ListAccounts(context.Background())
	require.NoError(t, err)
	// The duplicate accountId across groups is only counted once.
	require.Len(t, records, 2)

	alice := records[0]
	assert.Equal(t, "alice@acme.com", alice.Email)
	assert.Equal(t, "a1", alice.ExternalID)

	bob := records[1]
	assert.Equal(t, "Bob", bob.FullName)
	assert.Equal(t, "a2", bob.ExternalID)
}

func TestDeelDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/rest/v2/people", r.URL.Path)
		assert.Equal(t, "100", r.URL.Query().Get("limit"))
		assert.Equal(t, "0", r.URL.Query().Get("offset"))

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`{"data":[` +
			`{"worker_id":"w1","first_name":"Dana","last_name":"Employee","work_email":"dana@acme.com","person_status":"ACTIVE"},` +
			`{"worker_id":"w2","display_name":"Eve Contractor","emails":["eve@acme.com"],"person_status":"INACTIVE"}` +
			`]}`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewDeelDriver(client, "https://api.letsdeel.com/rest/v2").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 2)

	dana := records[0]
	assert.Equal(t, "dana@acme.com", dana.Email)
	assert.Equal(t, "Dana Employee", dana.FullName)
	assert.Equal(t, "w1", dana.ExternalID)
	require.NotNil(t, dana.Active)
	assert.True(t, *dana.Active)

	eve := records[1]
	assert.Equal(t, "eve@acme.com", eve.Email)
	assert.Equal(t, "Eve Contractor", eve.FullName)
	require.NotNil(t, eve.Active)
	assert.False(t, *eve.Active)
}

func TestPipedriveDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/users", r.URL.Path)
		assert.Equal(t, "100", r.URL.Query().Get("limit"))

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":7,"name":"Pat Pip","email":"pat@acme.com","active_flag":true}],"additional_data":{"pagination":{"more_items_in_collection":false}}}`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewPipedriveDriver(client, "https://api.pipedrive.com").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, "pat@acme.com", records[0].Email)
	assert.Equal(t, "7", records[0].ExternalID)
	require.NotNil(t, records[0].Active)
	assert.True(t, *records[0].Active)
}

func TestOneLoginDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/2/users", r.URL.Path)
		assert.Equal(t, "50", r.URL.Query().Get("limit"))
		assert.Equal(t, "1", r.URL.Query().Get("page"))

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`[` +
			`{"id":5,"username":"olive","email":"olive@acme.com","firstname":"Olive","lastname":"User","status":1},` +
			`{"id":6,"username":"suspended@acme.com","email":"","firstname":"Sam","lastname":"Suspended","status":2}` +
			`]`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewOneLoginDriver(client, "https://api.us.onelogin.com/api/2").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 2)

	olive := records[0]
	assert.Equal(t, "olive@acme.com", olive.Email)
	assert.Equal(t, "5", olive.ExternalID)
	require.NotNil(t, olive.Active)
	assert.True(t, *olive.Active)

	sam := records[1]
	assert.Equal(t, "suspended@acme.com", sam.Email)
	require.NotNil(t, sam.Active)
	assert.False(t, *sam.Active)
}

func TestSplunkDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/services/authentication/users", r.URL.Path)
		assert.Equal(t, "json", r.URL.Query().Get("output"))

		w.Header().Set("Content-Type", "application/json")

		_, _ = w.Write([]byte(`{"entry":[{"name":"admin","content":{"realname":"Splunk Admin","email":"admin@acme.com","roles":["admin","power"],"disabled":false}}]}`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewSplunkDriver(client, "https://splunk.acme.com:8089").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 1)

	admin := records[0]
	assert.Equal(t, "admin@acme.com", admin.Email)
	assert.Equal(t, "Splunk Admin", admin.FullName)
	assert.Equal(t, []string{"admin", "power"}, admin.Roles)
	require.NotNil(t, admin.Active)
	assert.True(t, *admin.Active)
}

func TestQualysDriver(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/2.0/fo/user/", r.URL.Path)
		assert.Equal(t, "list", r.URL.Query().Get("action"))
		assert.NotEmpty(t, r.Header.Get("X-Requested-With"))

		w.Header().Set("Content-Type", "application/xml")

		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<USER_LIST_OUTPUT>
  <RESPONSE>
    <USER_LIST>
      <USER>
        <LOGIN>jdoe</LOGIN>
        <FIRSTNAME>John</FIRSTNAME>
        <LASTNAME>Doe</LASTNAME>
        <EMAIL>jdoe@acme.com</EMAIL>
        <USER_ROLE>manager</USER_ROLE>
      </USER>
    </USER_LIST>
  </RESPONSE>
</USER_LIST_OUTPUT>`))
	}))
	defer srv.Close()

	client := &http.Client{Transport: &hostRewriter{target: srv.URL}}

	records, err := NewQualysDriver(client, "https://qualysapi.qualys.ca").ListAccounts(context.Background())
	require.NoError(t, err)
	require.Len(t, records, 1)

	u := records[0]
	assert.Equal(t, "jdoe@acme.com", u.Email)
	assert.Equal(t, "John Doe", u.FullName)
	assert.Equal(t, "jdoe", u.ExternalID)
	assert.Equal(t, []string{"manager"}, u.Roles)
}
