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
	"strings"

	"go.probo.inc/probo/pkg/coredata"
)

// AzureDevOpsDriver lists the users of an Azure DevOps organization through the
// Graph API (GET /_apis/graph/users). Pages are followed with the
// x-ms-continuation-token response header.
type AzureDevOpsDriver struct {
	httpClient *http.Client
	apiBase    string
}

var _ Driver = (*AzureDevOpsDriver)(nil)

const azureDevOpsGraphUsersPath = "/graph/users?api-version=7.1-preview.3"

func NewAzureDevOpsDriver(httpClient *http.Client, apiBase string) *AzureDevOpsDriver {
	return &AzureDevOpsDriver{
		httpClient: httpClient,
		apiBase:    apiBase,
	}
}

func (d *AzureDevOpsDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	continuation := ""
	for page := 0; page < maxPaginationPages; page++ {
		endpoint := d.apiBase + azureDevOpsGraphUsersPath
		if continuation != "" {
			endpoint += "&continuationToken=" + url.QueryEscape(continuation)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("cannot create azure devops graph users request: %w", err)
		}

		req.Header.Set("Accept", "application/json")

		httpResp, err := d.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("cannot execute azure devops graph users request: %w", err)
		}

		if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
			_ = httpResp.Body.Close()

			return nil, nameStatusError("azure devops graph users", httpResp.StatusCode)
		}

		var out struct {
			Value []struct {
				Descriptor    string `json:"descriptor"`
				DisplayName   string `json:"displayName"`
				PrincipalName string `json:"principalName"`
			} `json:"value"`
		}

		if err := json.NewDecoder(httpResp.Body).Decode(&out); err != nil {
			_ = httpResp.Body.Close()

			return nil, fmt.Errorf("cannot decode azure devops graph users response: %w", err)
		}

		continuation = httpResp.Header.Get("x-ms-continuation-token")
		_ = httpResp.Body.Close()

		for _, u := range out.Value {
			email := u.PrincipalName
			if !strings.Contains(email, "@") {
				email = ""
			}

			records = append(records, AccountRecord{
				Email:      email,
				FullName:   u.DisplayName,
				ExternalID: u.Descriptor,
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if continuation == "" {
			return records, nil
		}
	}

	return nil, ErrPaginationLimitReached
}
