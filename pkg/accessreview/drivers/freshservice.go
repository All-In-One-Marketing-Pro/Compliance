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

// FreshserviceDriver lists the agents of a Freshservice workspace through
// GET /api/v2/agents. Freshservice authenticates with HTTP Basic where the API
// key is the username, and paginates with per_page (max 100) and page
// (one-based).
type FreshserviceDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*FreshserviceDriver)(nil)

const (
	freshserviceAgentsPath     = "/agents"
	freshserviceAgentsPageSize = 100
)

type freshserviceAgent struct {
	ID         int64  `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email"`
	JobTitle   string `json:"job_title"`
	Active     bool   `json:"active"`
	Occasional bool   `json:"occasional"`
	CreatedAt  string `json:"created_at"`
}

func NewFreshserviceDriver(httpClient *http.Client, baseURL string) *FreshserviceDriver {
	return &FreshserviceDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *FreshserviceDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	for page := 1; page <= maxPaginationPages; page++ {
		agents, err := d.listAgents(ctx, page)
		if err != nil {
			return nil, err
		}

		for _, a := range agents {
			active := a.Active && !a.Occasional

			records = append(records, AccountRecord{
				Email:      a.Email,
				FullName:   joinName(a.FirstName, a.LastName),
				JobTitle:   a.JobTitle,
				Active:     &active,
				CreatedAt:  parseRFC3339Ptr(a.CreatedAt),
				ExternalID: strconv.FormatInt(a.ID, 10),
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if len(agents) < freshserviceAgentsPageSize {
			return records, nil
		}
	}

	return nil, ErrPaginationLimitReached
}

func (d *FreshserviceDriver) listAgents(ctx context.Context, page int) ([]freshserviceAgent, error) {
	endpoint, err := url.JoinPath(d.baseURL, freshserviceAgentsPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build freshservice agents URL: %w", err)
	}

	query := url.Values{}
	query.Set("per_page", strconv.Itoa(freshserviceAgentsPageSize))
	query.Set("page", strconv.Itoa(page))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create freshservice agents request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute freshservice agents request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("freshservice agents", httpResp.StatusCode)
	}

	var agents []freshserviceAgent
	if err := json.NewDecoder(httpResp.Body).Decode(&agents); err != nil {
		return nil, fmt.Errorf("cannot decode freshservice agents response: %w", err)
	}

	return agents, nil
}
