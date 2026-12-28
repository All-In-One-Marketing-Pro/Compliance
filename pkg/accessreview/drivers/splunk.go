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
	"strings"

	"go.probo.inc/probo/pkg/coredata"
)

// SplunkDriver lists the users of a Splunk deployment through the management
// REST endpoint GET /services/authentication/users.
type SplunkDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*SplunkDriver)(nil)

func NewSplunkDriver(httpClient *http.Client, baseURL string) *SplunkDriver {
	return &SplunkDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *SplunkDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	endpoint := strings.TrimRight(d.baseURL, "/") + "/services/authentication/users?output=json&count=1000"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create splunk users request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute splunk users request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("splunk users", httpResp.StatusCode)
	}

	var out struct {
		Entry []struct {
			Name    string `json:"name"`
			Content struct {
				RealName string   `json:"realname"`
				Email    string   `json:"email"`
				Roles    []string `json:"roles"`
				Disabled *bool    `json:"disabled"`
			} `json:"content"`
		} `json:"entry"`
	}

	if err := json.NewDecoder(httpResp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("cannot decode splunk users response: %w", err)
	}

	records := make([]AccountRecord, 0, len(out.Entry))
	for _, e := range out.Entry {
		fullName := e.Content.RealName
		if fullName == "" {
			fullName = e.Name
		}

		var active *bool
		if e.Content.Disabled != nil {
			v := !*e.Content.Disabled
			active = &v
		}

		records = append(records, AccountRecord{
			Email:      e.Content.Email,
			FullName:   fullName,
			Roles:      e.Content.Roles,
			Active:     active,
			ExternalID: e.Name,
			MFAStatus:  coredata.MFAStatusUnknown,
		})
	}

	return records, nil
}
