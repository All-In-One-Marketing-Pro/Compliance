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

// bambooHRDomainPattern keeps the company subdomain to what a DNS label holds
// so it can be joined into the API host without escaping.
var bambooHRDomainPattern = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?$`)

func bambooHRRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderBambooHR,
		DisplayName: "BambooHR",
		InitialAccountFunc: initialAccount(
			func(s coredata.BambooHRConnectorSettings) string {
				return s.CompanyDomain
			},
		),
		APIKey: &APIKeyConfig{
			// BambooHR authenticates with HTTP Basic where the API key is the
			// username and the password is ignored.
			Auth: APIKeyAuth{Mode: APIKeyAuthBasic},
			ExtraSettings: []ExtraSetting{
				{Key: "companyDomain", Label: "Company domain", Required: true},
			},
		},
		BuildProbeURL: func(conn *coredata.Connector, _ Endpoints) (string, error) {
			baseURL, err := bambooHRBaseURL(conn)
			if err != nil {
				return "", err
			}

			return baseURL + "/employees/directory", nil
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			baseURL, err := bambooHRBaseURL(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewBambooHRDriver(c, baseURL), nil
		},
	}
}

// bambooHRBaseURL builds the per-company API root. The company domain is the
// subdomain of the customer's BambooHR login (acme from acme.bamboohr.com).
func bambooHRBaseURL(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.BambooHRConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read bamboohr connector settings: %w", err)
	}

	domain := strings.ToLower(strings.TrimSpace(s.CompanyDomain))
	if !bambooHRDomainPattern.MatchString(domain) {
		return "", fmt.Errorf("cannot use bamboohr company domain %q: must be the company subdomain only", s.CompanyDomain)
	}

	return "https://api.bamboohr.com/api/groups/" + domain + "/v1", nil
}
