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

package provider

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/coredata"
)

// qualysKeyPattern asserts the `username:password` shape Qualys uses for HTTP
// Basic authentication.
var qualysKeyPattern = regexp.MustCompile(`^[^:\s]+:[\s\S]+$`)

func qualysRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderQualys,
		DisplayName: "Qualys",
		InitialAccountFunc: func(c *coredata.Connector) (string, string, error) {
			baseURL, err := qualysBaseURL(c)
			if err != nil {
				return "", "", err
			}

			name := strings.TrimPrefix(strings.TrimPrefix(baseURL, "https://"), "http://")

			return baseURL, name, nil
		},
		APIKey: &APIKeyConfig{
			Auth: APIKeyAuth{Mode: APIKeyAuthBasicUserPass},
			ExtraSettings: []ExtraSetting{
				{Key: "baseUrl", Label: "Qualys API URL", Required: true},
			},
			KeyFormat: &KeyFormat{
				Pattern: qualysKeyPattern,
				Example: "your_qualys_username:your_qualys_password",
			},
		},
		// Qualys rejects a request without the X-Requested-With header with a
		// 400, so the probe cannot be the framework's plain GET.
		Probe: func(ctx context.Context, c *http.Client, conn *coredata.Connector, _ Endpoints) error {
			baseURL, err := qualysBaseURL(conn)
			if err != nil {
				return err
			}

			req, err := http.NewRequestWithContext(
				ctx,
				http.MethodGet,
				baseURL+"/api/2.0/fo/user/?action=list&truncation_limit=1",
				nil,
			)
			if err != nil {
				return fmt.Errorf("cannot create qualys probe request: %w", err)
			}

			req.Header.Set("X-Requested-With", "Probo")

			return sendProbe(c, req, func(resp *http.Response) error { return probeVerdict(resp) })
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			baseURL, err := qualysBaseURL(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewQualysDriver(c, baseURL), nil
		},
	}
}

// qualysBaseURL normalizes the customer's Qualys API host, e.g.
// https://qualysapi.qualys.ca (Canada) or https://qualysapi.qualys.com.
func qualysBaseURL(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.QualysConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read qualys connector settings: %w", err)
	}

	baseURL, err := normalizeSelfHostedBaseURL(s.BaseURL)
	if err != nil {
		return "", fmt.Errorf("cannot read qualys base url: %w", err)
	}

	return baseURL, nil
}
