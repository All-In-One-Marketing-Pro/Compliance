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

// freshworksDomainPattern keeps the helpdesk subdomain to what a DNS label
// holds so it can be joined into the API host without escaping.
var freshworksDomainPattern = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?$`)

func freshdeskRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderFreshdesk,
		DisplayName: "Freshdesk",
		InitialAccountFunc: initialAccount(
			func(s coredata.FreshdeskConnectorSettings) string {
				return s.Domain
			},
		),
		APIKey: &APIKeyConfig{
			// Freshdesk authenticates with HTTP Basic where the API key is the
			// username and the password is ignored.
			Auth: APIKeyAuth{Mode: APIKeyAuthBasic},
			ExtraSettings: []ExtraSetting{
				{Key: "domain", Label: "Domain", Required: true},
			},
		},
		BuildProbeURL: func(conn *coredata.Connector, _ Endpoints) (string, error) {
			baseURL, err := freshdeskBaseURL(conn)
			if err != nil {
				return "", err
			}

			return baseURL + "/agents?per_page=1", nil
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			baseURL, err := freshdeskBaseURL(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewFreshdeskDriver(c, baseURL), nil
		},
	}
}

// freshdeskBaseURL builds the per-helpdesk API root. The domain is the
// subdomain of the customer's Freshdesk login (acme from acme.freshdesk.com).
func freshdeskBaseURL(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.FreshdeskConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read freshdesk connector settings: %w", err)
	}

	domain := strings.ToLower(strings.TrimSpace(s.Domain))
	if !freshworksDomainPattern.MatchString(domain) {
		return "", fmt.Errorf("cannot use freshdesk domain %q: must be the helpdesk subdomain only", s.Domain)
	}

	return "https://" + domain + ".freshdesk.com/api/v2", nil
}
