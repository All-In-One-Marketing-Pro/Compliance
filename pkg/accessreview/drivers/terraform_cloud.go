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

// TerraformCloudDriver lists the members of an HCP Terraform (Terraform Cloud)
// organization through GET /organizations/{org}/organization-memberships.
// The endpoint is a JSON:API list with page[number]/page[size] pagination.
type TerraformCloudDriver struct {
	httpClient   *http.Client
	baseURL      string
	organization string
}

var _ Driver = (*TerraformCloudDriver)(nil)

const (
	terraformCloudMembershipsPath = "/organization-memberships"
	terraformCloudPageSize        = 100
)

type terraformCloudMembership struct {
	ID         string `json:"id"`
	Attributes struct {
		Email    string `json:"email"`
		Status   string `json:"status"`
		Username string `json:"username"`
	} `json:"attributes"`
}

type terraformCloudMembershipsResponse struct {
	Data []terraformCloudMembership `json:"data"`
	Meta struct {
		Pagination struct {
			TotalPages  int `json:"total-pages"`
			CurrentPage int `json:"current-page"`
		} `json:"pagination"`
	} `json:"meta"`
}

func NewTerraformCloudDriver(httpClient *http.Client, baseURL, organization string) *TerraformCloudDriver {
	return &TerraformCloudDriver{
		httpClient:   httpClient,
		baseURL:      baseURL,
		organization: organization,
	}
}

func (d *TerraformCloudDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	for page := 1; page <= maxPaginationPages; page++ {
		resp, err := d.listMemberships(ctx, page)
		if err != nil {
			return nil, err
		}

		for _, m := range resp.Data {
			active := m.Attributes.Status == "active"

			fullName := m.Attributes.Username
			if fullName == "" {
				fullName = m.Attributes.Email
			}

			records = append(records, AccountRecord{
				Email:      m.Attributes.Email,
				FullName:   fullName,
				Active:     &active,
				ExternalID: m.ID,
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if len(resp.Data) < terraformCloudPageSize {
			return records, nil
		}

		if resp.Meta.Pagination.TotalPages > 0 && page >= resp.Meta.Pagination.TotalPages {
			return records, nil
		}
	}

	return nil, ErrPaginationLimitReached
}

func (d *TerraformCloudDriver) listMemberships(ctx context.Context, page int) (*terraformCloudMembershipsResponse, error) {
	endpoint, err := url.JoinPath(d.baseURL, "organizations", d.organization, terraformCloudMembershipsPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build terraform cloud memberships URL: %w", err)
	}

	query := url.Values{}
	query.Set("page[number]", strconv.Itoa(page))
	query.Set("page[size]", strconv.Itoa(terraformCloudPageSize))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create terraform cloud memberships request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute terraform cloud memberships request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("terraform cloud memberships", httpResp.StatusCode)
	}

	var resp terraformCloudMembershipsResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("cannot decode terraform cloud memberships response: %w", err)
	}

	return &resp, nil
}
