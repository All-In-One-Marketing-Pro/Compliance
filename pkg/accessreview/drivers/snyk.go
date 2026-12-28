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
	"slices"
	"strings"

	"go.probo.inc/probo/pkg/coredata"
)

// SnykDriver lists the members of every Snyk group the token can see: the
// group ids come from GET /v1/orgs and each group's members from
// GET /v1/group/{groupId}/members (one request per group, rate limited by
// Snyk to one per minute).
type SnykDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*SnykDriver)(nil)

func NewSnykDriver(httpClient *http.Client, baseURL string) *SnykDriver {
	return &SnykDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *SnykDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	var orgs struct {
		Orgs []struct {
			GroupID string `json:"groupId"`
		} `json:"orgs"`
	}

	if err := d.getJSON(ctx, "/v1/orgs", &orgs); err != nil {
		return nil, err
	}

	groupIDs := make([]string, 0, len(orgs.Orgs))
	for _, org := range orgs.Orgs {
		if org.GroupID != "" && !slices.Contains(groupIDs, org.GroupID) {
			groupIDs = append(groupIDs, org.GroupID)
		}
	}

	slices.Sort(groupIDs)

	records := make([]AccountRecord, 0)
	for _, groupID := range groupIDs {
		var members []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			Username  string `json:"username"`
			Email     string `json:"email"`
			GroupRole string `json:"groupRole"`
		}

		if err := d.getJSON(ctx, "/v1/group/"+url.PathEscape(groupID)+"/members", &members); err != nil {
			return nil, err
		}

		for _, m := range members {
			email := m.Email
			if email == "" {
				email = m.Username
			}

			var roles []string
			if m.GroupRole != "" {
				roles = []string{m.GroupRole}
			}

			records = append(records, AccountRecord{
				Email:      email,
				FullName:   m.Name,
				Roles:      roles,
				ExternalID: m.ID,
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}
	}

	return records, nil
}

func (d *SnykDriver) getJSON(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(d.baseURL, "/")+path, nil)
	if err != nil {
		return fmt.Errorf("cannot create snyk request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("cannot execute snyk request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nameStatusError("snyk request", httpResp.StatusCode)
	}

	if err := json.NewDecoder(httpResp.Body).Decode(out); err != nil {
		return fmt.Errorf("cannot decode snyk response: %w", err)
	}

	return nil
}
