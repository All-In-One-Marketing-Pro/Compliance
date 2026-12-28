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
	"strings"

	"go.probo.inc/probo/pkg/coredata"
)

// ConfluenceDriver lists the users of a Confluence Cloud site. Confluence has
// no "list all users" endpoint, so the driver unions the members of every
// group the credential can see: GET /wiki/rest/api/group pages the groups and
// GET /wiki/rest/api/group/{groupId}/membersByGroupId pages each group's
// members.
type ConfluenceDriver struct {
	httpClient *http.Client
	siteURL    string
}

var _ Driver = (*ConfluenceDriver)(nil)

const (
	confluenceGroupsPath     = "/wiki/rest/api/group"
	confluenceGroupPageSize  = 100
	confluenceMemberPageSize = 200
)

type confluenceGroup struct {
	ID string `json:"id"`
}

type confluenceUser struct {
	AccountID   string `json:"accountId"`
	DisplayName string `json:"displayName"`
	PublicName  string `json:"publicName"`
	Email       string `json:"email"`
}

func NewConfluenceDriver(httpClient *http.Client, siteURL string) *ConfluenceDriver {
	return &ConfluenceDriver{
		httpClient: httpClient,
		siteURL:    siteURL,
	}
}

func (d *ConfluenceDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)
	seen := make(map[string]bool)

	start := 0
	for page := 0; page < maxPaginationPages; page++ {
		endpoint := strings.TrimRight(d.siteURL, "/") +
			confluenceGroupsPath +
			"?limit=" + strconv.Itoa(confluenceGroupPageSize) +
			"&start=" + strconv.Itoa(start)

		var groups []confluenceGroup
		if err := d.getJSON(ctx, endpoint, &groups); err != nil {
			return nil, err
		}

		for _, group := range groups {
			if err := d.collectGroupMembers(ctx, group.ID, &records, seen); err != nil {
				return nil, err
			}
		}

		if len(groups) < confluenceGroupPageSize {
			return records, nil
		}

		start += len(groups)
	}

	return nil, ErrPaginationLimitReached
}

func (d *ConfluenceDriver) collectGroupMembers(
	ctx context.Context,
	groupID string,
	records *[]AccountRecord,
	seen map[string]bool,
) error {
	start := 0
	for page := 0; page < maxPaginationPages; page++ {
		endpoint := strings.TrimRight(d.siteURL, "/") +
			"/wiki/rest/api/group/" + url.PathEscape(groupID) + "/membersByGroupId" +
			"?limit=" + strconv.Itoa(confluenceMemberPageSize) +
			"&start=" + strconv.Itoa(start)

		var out struct {
			Results []confluenceUser `json:"results"`
		}

		if err := d.getJSON(ctx, endpoint, &out); err != nil {
			return err
		}

		for _, u := range out.Results {
			key := u.AccountID
			if key == "" {
				key = strings.ToLower(strings.TrimSpace(u.Email))
			}

			if key == "" || seen[key] {
				continue
			}

			seen[key] = true

			fullName := u.DisplayName
			if fullName == "" {
				fullName = u.PublicName
			}

			*records = append(*records, AccountRecord{
				Email:      u.Email,
				FullName:   fullName,
				ExternalID: u.AccountID,
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if len(out.Results) < confluenceMemberPageSize {
			return nil
		}

		start += len(out.Results)
	}

	return ErrPaginationLimitReached
}

func (d *ConfluenceDriver) getJSON(ctx context.Context, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("cannot create confluence request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("cannot execute confluence request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nameStatusError("confluence request", httpResp.StatusCode)
	}

	if err := json.NewDecoder(httpResp.Body).Decode(out); err != nil {
		return fmt.Errorf("cannot decode confluence response: %w", err)
	}

	return nil
}
