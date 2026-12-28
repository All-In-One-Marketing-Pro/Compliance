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

// JumpCloudDriver lists the directory users of a JumpCloud tenant through
// GET /api/v2/users. JumpCloud returns a JSON array and paginates with
// limit/skip query parameters.
type JumpCloudDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*JumpCloudDriver)(nil)

const (
	jumpCloudUsersPath     = "/users"
	jumpCloudUsersPageSize = 100
)

type jumpCloudUser struct {
	ID            string `json:"_id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	FirstName     string `json:"firstname"`
	LastName      string `json:"lastname"`
	Activated     bool   `json:"activated"`
	Suspended     bool   `json:"suspended"`
	AccountLocked bool   `json:"accountLocked"`
	Created       string `json:"created"`
}

func NewJumpCloudDriver(httpClient *http.Client, baseURL string) *JumpCloudDriver {
	return &JumpCloudDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *JumpCloudDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	skip := 0
	for page := 0; page < maxPaginationPages; page++ {
		users, err := d.listUsers(ctx, skip)
		if err != nil {
			return nil, err
		}

		for _, u := range users {
			email := u.Email
			if email == "" {
				email = u.Username
			}

			active := u.Activated && !u.Suspended && !u.AccountLocked

			records = append(records, AccountRecord{
				Email:      email,
				FullName:   joinName(u.FirstName, u.LastName),
				Active:     &active,
				CreatedAt:  parseRFC3339Ptr(u.Created),
				ExternalID: u.ID,
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if len(users) < jumpCloudUsersPageSize {
			return records, nil
		}

		skip += len(users)
	}

	return nil, ErrPaginationLimitReached
}

func (d *JumpCloudDriver) listUsers(ctx context.Context, skip int) ([]jumpCloudUser, error) {
	endpoint, err := url.JoinPath(d.baseURL, jumpCloudUsersPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build jumpcloud users URL: %w", err)
	}

	query := url.Values{}
	query.Set("limit", strconv.Itoa(jumpCloudUsersPageSize))
	query.Set("skip", strconv.Itoa(skip))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create jumpcloud users request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute jumpcloud users request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("jumpcloud users", httpResp.StatusCode)
	}

	var users []jumpCloudUser
	if err := json.NewDecoder(httpResp.Body).Decode(&users); err != nil {
		return nil, fmt.Errorf("cannot decode jumpcloud users response: %w", err)
	}

	return users, nil
}
