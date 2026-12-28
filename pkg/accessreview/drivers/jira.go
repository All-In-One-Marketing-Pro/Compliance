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
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"go.probo.inc/probo/pkg/coredata"
)

// JiraDriver lists the Atlassian accounts visible to a Jira Cloud site through
// GET /rest/api/3/users/search (the "Get all users" endpoint). The endpoint is
// paginated with startAt/maxResults and returns accountId, accountType,
// displayName, active and — when the site's privacy settings allow it —
// emailAddress.
type JiraDriver struct {
	httpClient *http.Client
	siteURL    string
}

var _ Driver = (*JiraDriver)(nil)

const (
	jiraUsersSearchPath = "/rest/api/3/users/search"
	jiraUsersPageSize   = 50
)

type jiraUser struct {
	AccountID    string `json:"accountId"`
	AccountType  string `json:"accountType"`
	EmailAddress string `json:"emailAddress"`
	DisplayName  string `json:"displayName"`
	Active       bool   `json:"active"`
}

func NewJiraDriver(httpClient *http.Client, siteURL string) *JiraDriver {
	return &JiraDriver{
		httpClient: httpClient,
		siteURL:    siteURL,
	}
}

func (d *JiraDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	startAt := 0
	for page := 0; page < maxPaginationPages; page++ {
		users, err := d.listUsers(ctx, startAt)
		if err != nil {
			return nil, err
		}

		for _, u := range users {
			// app accountType entries are installed apps, not people.
			if u.AccountType == "app" {
				continue
			}

			active := u.Active
			records = append(records, AccountRecord{
				Email:      u.EmailAddress,
				FullName:   u.DisplayName,
				Active:     &active,
				ExternalID: u.AccountID,
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if len(users) < jiraUsersPageSize {
			return records, nil
		}

		startAt += len(users)
	}

	return nil, ErrPaginationLimitReached
}

func (d *JiraDriver) listUsers(ctx context.Context, startAt int) ([]jiraUser, error) {
	endpoint, err := url.JoinPath(d.siteURL, jiraUsersSearchPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build jira users URL: %w", err)
	}

	query := url.Values{}
	query.Set("startAt", strconv.Itoa(startAt))
	query.Set("maxResults", strconv.Itoa(jiraUsersPageSize))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create jira users request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute jira users request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("jira users", httpResp.StatusCode)
	}

	var users []jiraUser
	if err := json.NewDecoder(httpResp.Body).Decode(&users); err != nil {
		return nil, fmt.Errorf("cannot decode jira users response: %w", err)
	}

	return users, nil
}
