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

// PipedriveDriver lists the users of a Pipedrive account through
// GET /v1/users, paginated with limit/start.
type PipedriveDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*PipedriveDriver)(nil)

const pipedriveUsersPageSize = 100

func NewPipedriveDriver(httpClient *http.Client, baseURL string) *PipedriveDriver {
	return &PipedriveDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *PipedriveDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	start := 0
	for page := 0; page < maxPaginationPages; page++ {
		endpoint := strings.TrimRight(d.baseURL, "/") +
			"/v1/users?limit=" + strconv.Itoa(pipedriveUsersPageSize) +
			"&start=" + strconv.Itoa(start)

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("cannot create pipedrive users request: %w", err)
		}

		req.Header.Set("Accept", "application/json")

		httpResp, err := d.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("cannot execute pipedrive users request: %w", err)
		}

		if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
			_ = httpResp.Body.Close()

			return nil, nameStatusError("pipedrive users", httpResp.StatusCode)
		}

		var out struct {
			Success bool `json:"success"`
			Data    []struct {
				ID         int64  `json:"id"`
				Name       string `json:"name"`
				Email      string `json:"email"`
				ActiveFlag bool   `json:"active_flag"`
			} `json:"data"`
			AdditionalData struct {
				Pagination struct {
					MoreItems bool `json:"more_items_in_collection"`
				} `json:"pagination"`
			} `json:"additional_data"`
		}

		if err := json.NewDecoder(httpResp.Body).Decode(&out); err != nil {
			_ = httpResp.Body.Close()

			return nil, fmt.Errorf("cannot decode pipedrive users response: %w", err)
		}

		_ = httpResp.Body.Close()

		for _, u := range out.Data {
			active := u.ActiveFlag

			records = append(records, AccountRecord{
				Email:      u.Email,
				FullName:   u.Name,
				Active:     &active,
				ExternalID: strconv.FormatInt(u.ID, 10),
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if !out.AdditionalData.Pagination.MoreItems || len(out.Data) == 0 {
			return records, nil
		}

		start += len(out.Data)
	}

	return nil, ErrPaginationLimitReached
}
