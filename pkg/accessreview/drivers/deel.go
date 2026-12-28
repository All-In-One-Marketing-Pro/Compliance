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

// DeelDriver lists the people (employees, contractors and EOR workers) of a
// Deel organization through GET /rest/v2/people, paginated with
// limit/offset.
type DeelDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*DeelDriver)(nil)

const deelPeoplePageSize = 100

func NewDeelDriver(httpClient *http.Client, baseURL string) *DeelDriver {
	return &DeelDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *DeelDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	records := make([]AccountRecord, 0)

	offset := 0
	for page := 0; page < maxPaginationPages; page++ {
		endpoint := strings.TrimRight(d.baseURL, "/") +
			"/people?limit=" + strconv.Itoa(deelPeoplePageSize) +
			"&offset=" + strconv.Itoa(offset)

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("cannot create deel people request: %w", err)
		}

		req.Header.Set("Accept", "application/json")

		httpResp, err := d.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("cannot execute deel people request: %w", err)
		}

		if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
			_ = httpResp.Body.Close()

			return nil, nameStatusError("deel people", httpResp.StatusCode)
		}

		var out struct {
			Data []map[string]any `json:"data"`
		}

		decoder := json.NewDecoder(httpResp.Body)
		decoder.UseNumber()

		if err := decoder.Decode(&out); err != nil {
			_ = httpResp.Body.Close()

			return nil, fmt.Errorf("cannot decode deel people response: %w", err)
		}

		_ = httpResp.Body.Close()

		for _, person := range out.Data {
			fullName := deelString(person, "display_name", "full_name", "name")
			if fullName == "" {
				fullName = joinName(deelString(person, "first_name"), deelString(person, "last_name"))
			}

			var active *bool
			switch {
			case deelString(person, "person_status") != "":
				v := strings.EqualFold(deelString(person, "person_status"), "ACTIVE")
				active = &v
			case deelString(person, "hiring_status") != "":
				v := strings.EqualFold(deelString(person, "hiring_status"), "active")
				active = &v
			}

			records = append(records, AccountRecord{
				Email:      deelEmail(person),
				FullName:   fullName,
				JobTitle:   deelString(person, "job_title"),
				Active:     active,
				ExternalID: deelString(person, "id", "worker_id", "hris_profile_id"),
				MFAStatus:  coredata.MFAStatusUnknown,
			})
		}

		if len(out.Data) < deelPeoplePageSize {
			return records, nil
		}

		offset += len(out.Data)
	}

	return nil, ErrPaginationLimitReached
}

func deelString(person map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := person[key]; ok {
			if s := deelScalar(v); s != "" {
				return s
			}
		}
	}

	return ""
}

func deelEmail(person map[string]any) string {
	if email := deelString(person, "work_email", "email"); email != "" {
		return email
	}

	switch emails := person["emails"].(type) {
	case string:
		return strings.TrimSpace(emails)
	case []any:
		for _, item := range emails {
			switch e := item.(type) {
			case string:
				if strings.TrimSpace(e) != "" {
					return strings.TrimSpace(e)
				}
			case map[string]any:
				for _, key := range []string{"email", "address", "value"} {
					if s := deelScalar(e[key]); s != "" {
						return s
					}
				}
			}
		}
	case map[string]any:
		for _, key := range []string{"primary", "work", "value"} {
			if s := deelScalar(emails[key]); s != "" {
				return s
			}
		}
	}

	return ""
}

func deelScalar(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(t)
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}

		return "false"
	case map[string]any:
		for _, key := range []string{"email", "address", "value", "name"} {
			if s := deelScalar(t[key]); s != "" {
				return s
			}
		}
	}

	return ""
}
