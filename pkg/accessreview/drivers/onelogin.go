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
	"strconv"
	"strings"

	"go.probo.inc/probo/pkg/coredata"
)

// OneLoginDriver lists the users of a OneLogin account through
// GET /api/2/users, paginated with limit/page (50 per page).
type OneLoginDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*OneLoginDriver)(nil)

const oneLoginUsersPageSize = 50

func NewOneLoginDriver(httpClient *http.Client, baseURL string) *OneLoginDriver {
	return &OneLoginDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *OneLoginDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	for page := 1; page <= maxPaginationPages; page++ {
		endpoint := strings.TrimRight(d.baseURL, "/") +
			"/users?limit=" + strconv.Itoa(oneLoginUsersPageSize) +
			"&page=" + strconv.Itoa(page)

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("cannot create onelogin users request: %w", err)
		}

		req.Header.Set("Accept", "application/json")

		httpResp, err := d.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("cannot execute onelogin users request: %w", err)
		}

		if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
			_ = httpResp.Body.Close()

			return nil, nameStatusError("onelogin users", httpResp.StatusCode)
		}

		var users []struct {
			ID        int64  `json:"id"`
			Username  string `json:"username"`
			Email     string `json:"email"`
			FirstName string `json:"firstname"`
			LastName  string `json:"lastname"`
			Status    int    `json:"status"`
		}

		if err := json.NewDecoder(httpResp.Body).Decode(&users); err != nil {
			_ = httpResp.Body.Close()

			return nil, fmt.Errorf("cannot decode onelogin users response: %w", err)
		}

		_ = httpResp.Body.Close()

		for _, u := range users {
			email := u.Email
			if email == "" {
				email = u.Username
			}

			// OneLogin user status 1 is active; every other status
			// (unactivated, suspended, locked, password expired) is not.
			active := u.Status == 1

			records = append(records, AccountRecord{
				Email:      email,
				FullName:   joinName(u.FirstName, u.LastName),
				Active:     &active,
				ExternalID: strconv.FormatInt(u.ID, 10),
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if len(users) < oneLoginUsersPageSize {
			return records, nil
		}
	}

	return nil, ErrPaginationLimitReached
}
