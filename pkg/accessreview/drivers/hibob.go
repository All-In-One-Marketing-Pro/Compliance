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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"go.probo.inc/probo/pkg/coredata"
)

// HiBobDriver lists the employees of a HiBob (Bob) workspace through
// POST /v1/people/search. The endpoint returns all matching employees in one
// response (no pagination) and answers with the requested fields as
// slash-prefixed flat keys (e.g. "/root/email"), sometimes alongside the same
// value nested under its category object.
type HiBobDriver struct {
	httpClient *http.Client
	baseURL    string
}

var _ Driver = (*HiBobDriver)(nil)

const hiBobPeopleSearchPath = "/people/search"

func NewHiBobDriver(httpClient *http.Client, baseURL string) *HiBobDriver {
	return &HiBobDriver{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (d *HiBobDriver) ListAccounts(ctx context.Context) ([]AccountRecord, error) {
	payload := map[string]any{
		"showInactive": true,
		"fields": []string{
			"root.id",
			"root.email",
			"root.firstName",
			"root.lastName",
			"root.displayName",
			"internal.status",
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("cannot marshal hibob people search request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		strings.TrimRight(d.baseURL, "/")+hiBobPeopleSearchPath,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot create hibob people search request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	httpResp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot execute hibob people search request: %w", err)
	}

	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return nil, nameStatusError("hibob people search", httpResp.StatusCode)
	}

	var out struct {
		Employees []map[string]any `json:"employees"`
	}

	decoder := json.NewDecoder(httpResp.Body)
	decoder.UseNumber()

	if err := decoder.Decode(&out); err != nil {
		return nil, fmt.Errorf("cannot decode hibob people search response: %w", err)
	}

	records := make([]AccountRecord, 0, len(out.Employees))
	for _, employee := range out.Employees {
		fullName := hiBobField(employee, "root", "displayName")
		if fullName == "" {
			fullName = joinName(
				hiBobField(employee, "root", "firstName"),
				hiBobField(employee, "root", "lastName"),
			)
		}

		var active *bool
		if status := hiBobField(employee, "internal", "status"); status != "" {
			v := strings.EqualFold(status, "Active")
			active = &v
		}

		records = append(records, AccountRecord{
			Email:      hiBobField(employee, "root", "email"),
			FullName:   fullName,
			Active:     active,
			ExternalID: hiBobField(employee, "root", "id"),
			MFAStatus:  coredata.MFAStatusUnknown,
		})
	}

	return records, nil
}

// hiBobField reads a requested field out of a search response employee by
// trying the slash-prefixed flat key, the plain path and the nested object.
func hiBobField(employee map[string]any, category, field string) string {
	for _, key := range []string{
		"/" + category + "/" + field,
		category + "/" + field,
		category + "." + field,
	} {
		if v, ok := employee[key]; ok {
			if s := hiBobScalar(v); s != "" {
				return s
			}
		}
	}

	if nested, ok := employee[category].(map[string]any); ok {
		if v, ok := nested[field]; ok {
			if s := hiBobScalar(v); s != "" {
				return s
			}
		}
	}

	if v, ok := employee[field]; ok {
		return hiBobScalar(v)
	}

	return ""
}

func hiBobScalar(v any) string {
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
		for _, key := range []string{"value", "displayName", "id"} {
			if s, ok := t[key]; ok {
				if out := hiBobScalar(s); out != "" {
					return out
				}
			}
		}
	}

	return ""
}
