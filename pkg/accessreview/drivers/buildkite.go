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

// BuildkiteDriver lists the members of a Buildkite organization through
// GET /v2/organizations/{slug}/members. Buildkite paginates with per_page
// (max 100) and page (one-based).
type BuildkiteDriver struct {
	httpClient       *http.Client
	baseURL          string
	organizationSlug string
}

var _ Driver = (*BuildkiteDriver)(nil)

const (
	buildkiteMembersPath     = "/members"
	buildkiteMembersPageSize = 100
)

type buildkiteMember struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	SSOMode string `json:"sso_mode"`
}

func NewBuildkiteDriver(httpClient *http.Client, baseURL, organizationSlug string) *BuildkiteDriver {
	return &BuildkiteDriver{
		httpClient:       httpClient,
		baseURL:          baseURL,
		organizationSlug: organizationSlug,
	}
}

func (d *BuildkiteDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	for page := 1; page <= maxPaginationPages; page++ {
		members, err := d.listMembers(ctx, page)
		if err != nil {
			return nil, err
		}

		for _, m := range members {
			var roles []string
			if m.Role != "" {
				roles = []string{m.Role}
			}

			records = append(records, AccountRecord{
				Email:      m.Email,
				FullName:   m.Name,
				Roles:      roles,
				ExternalID: m.ID,
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if len(members) < buildkiteMembersPageSize {
			return records, nil
		}
	}

	return nil, ErrPaginationLimitReached
}

func (d *BuildkiteDriver) listMembers(ctx context.Context, page int) ([]buildkiteMember, error) {
	endpoint, err := url.JoinPath(d.baseURL, "organizations", d.organizationSlug, buildkiteMembersPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build buildkite members URL: %w", err)
	}

	query := url.Values{}
	query.Set("per_page", strconv.Itoa(buildkiteMembersPageSize))
	query.Set("page", strconv.Itoa(page))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create buildkite members request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute buildkite members request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("buildkite members", httpResp.StatusCode)
	}

	var members []buildkiteMember
	if err := json.NewDecoder(httpResp.Body).Decode(&members); err != nil {
		return nil, fmt.Errorf("cannot decode buildkite members response: %w", err)
	}

	return members, nil
}
