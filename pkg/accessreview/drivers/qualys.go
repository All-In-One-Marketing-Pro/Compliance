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
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"

	"go.probo.inc/probo/pkg/coredata"
)

// QualysDriver lists the users of a Qualys subscription through the FO API
// (GET /api/2.0/fo/user/?action=list). Qualys answers XML and requires the
// X-Requested-With header on every v2 API call.
type QualysDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*QualysDriver)(nil)

func NewQualysDriver(httpClient *http.Client, baseURL string) *QualysDriver {
	return &QualysDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *QualysDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	endpoint := strings.TrimRight(d.baseURL, "/") +
		"/api/2.0/fo/user/?action=list&truncation_limit=1000"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create qualys users request: %w", err)
	}

	req.Header.Set("X-Requested-With", "Probo")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute qualys users request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("qualys users", httpResp.StatusCode)
	}

	var out struct {
		Response struct {
			UserList struct {
				Users []struct {
					Login     string `xml:"LOGIN"`
					FirstName string `xml:"FIRSTNAME"`
					LastName  string `xml:"LASTNAME"`
					Email     string `xml:"EMAIL"`
					Role      string `xml:"USER_ROLE"`
				} `xml:"USER"`
			} `xml:"USER_LIST"`
		} `xml:"RESPONSE"`
	}

	if err := xml.NewDecoder(httpResp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("cannot decode qualys users response: %w", err)
	}

	records := make([]AccountRecord, 0, len(out.Response.UserList.Users))
	for _, u := range out.Response.UserList.Users {
		var roles []string
		if u.Role != "" {
			roles = []string{u.Role}
		}

		records = append(records, AccountRecord{
			Email:      u.Email,
			FullName:   joinName(u.FirstName, u.LastName),
			Roles:      roles,
			ExternalID: u.Login,
			MFAStatus:  coredata.MFAStatusUnknown,
		})
	}

	return records, nil
}
