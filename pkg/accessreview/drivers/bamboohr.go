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

// BambooHRDriver lists the employees in the BambooHR employee directory
// (GET /employees/directory). BambooHR authenticates with HTTP Basic where the
// API key is the username, so the base URL already carries the company
// subdomain and the API group path.
type BambooHRDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*BambooHRDriver)(nil)

const bambooHRDirectoryPath = "/employees/directory"

type bambooHRDirectory struct {
	Employees []bambooHREmployee `json:"employees"`
}

type bambooHREmployee struct {
	ID           json.Number `json:"id"`
	DisplayName  string      `json:"displayName"`
	FirstName    string      `json:"firstName"`
	LastName     string      `json:"lastName"`
	WorkEmail    string      `json:"workEmail"`
	Email        string      `json:"email"`
	JobTitle     string      `json:"jobTitle"`
	Status       string      `json:"status"`
	SupervisorID json.Number `json:"supervisorId"`
}

func NewBambooHRDriver(httpClient *http.Client, baseURL string) *BambooHRDriver {
	return &BambooHRDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *BambooHRDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	endpoint, err := url.JoinPath(d.baseURL, bambooHRDirectoryPath)
	if err != nil {
		return nil, fmt.Errorf("cannot build bamboohr directory URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create bamboohr directory request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute bamboohr directory request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("bamboohr directory", httpResp.StatusCode)
	}

	var directory bambooHRDirectory
	if err := json.NewDecoder(httpResp.Body).Decode(&directory); err != nil {
		return nil, fmt.Errorf("cannot decode bamboohr directory response: %w", err)
	}

	records := make([]AccountRecord, 0, len(directory.Employees))
	for _, e := range directory.Employees {
		fullName := strings.TrimSpace(e.DisplayName)
		if fullName == "" {
			fullName = joinName(e.FirstName, e.LastName)
		}

		email := strings.TrimSpace(e.WorkEmail)
		if email == "" {
			email = strings.TrimSpace(e.Email)
		}

		active := strings.EqualFold(e.Status, "active")
		record := AccountRecord{
			Email:      email,
			FullName:   fullName,
			JobTitle:   strings.TrimSpace(e.JobTitle),
			Active:     &active,
			ExternalID: strings.TrimSpace(e.ID.String()),
			MFAStatus:  coredata.MFAStatusUnknown,
		}

		records = append(records, record)
	}

	return records, nil
}
