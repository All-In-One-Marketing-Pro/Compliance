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
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"go.probo.inc/probo/pkg/coredata"
)

// KnowBe4Driver lists the users of a KnowBe4 account through GET /v1/users.
// KnowBe4 serves the Reporting API from a region-specific host and paginates
// with page/per_page (max 500).
type KnowBe4Driver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*KnowBe4Driver)(nil)

const (
	knowBe4UsersPath     = "/users"
	knowBe4UsersPageSize = 500
)

type knowBe4User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	JobTitle  string `json:"job_title"`
	Status    string `json:"status"`
}

func NewKnowBe4Driver(httpClient *http.Client, baseURL string) *KnowBe4Driver {
	return &KnowBe4Driver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *KnowBe4Driver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	for page := 1; page <= maxPaginationPages; page++ {
		users, err := d.listUsers(ctx, page)
		if err != nil {
			return nil, err
		}

		for _, u := range users {
			active := strings.EqualFold(u.Status, "active")

			records = append(records, AccountRecord{
				Email:      u.Email,
				FullName:   joinName(u.FirstName, u.LastName),
				JobTitle:   u.JobTitle,
				Active:     &active,
				ExternalID: strconv.FormatInt(u.ID, 10),
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if len(users) < knowBe4UsersPageSize {
			return records, nil
		}
	}

	return nil, ErrPaginationLimitReached
}

func (d *KnowBe4Driver) listUsers(ctx context.Context, page int) ([]knowBe4User, error) {
	endpoint, err := url.JoinPath(d.baseURL, knowBe4UsersPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build knowbe4 users URL: %w", err)
	}

	query := url.Values{}
	query.Set("page", strconv.Itoa(page))
	query.Set("per_page", strconv.Itoa(knowBe4UsersPageSize))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create knowbe4 users request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute knowbe4 users request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("knowbe4 users", httpResp.StatusCode)
	}

	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read knowbe4 users response: %w", err)
	}

	trimmed := strings.TrimSpace(string(body))

	// The Reporting API historically returned a bare array and some endpoints
	// wrap the list in an object; accept both shapes.
	if strings.HasPrefix(trimmed, "{") {
		var wrapped struct {
			Users []knowBe4User `json:"users"`
		}

		if err := json.Unmarshal(body, &wrapped); err != nil {
			return nil, fmt.Errorf("cannot decode knowbe4 users response: %w", err)
		}

		return wrapped.Users, nil
	}

	var users []knowBe4User
	if err := json.Unmarshal(body, &users); err != nil {
		return nil, fmt.Errorf("cannot decode knowbe4 users response: %w", err)
	}

	return users, nil
}
