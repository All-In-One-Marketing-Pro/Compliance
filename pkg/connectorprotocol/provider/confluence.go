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

// confluenceKeyPattern asserts the `email:api_token` shape, the same Atlassian
// API-token credential pair the Jira connector takes.
var confluenceKeyPattern = regexp.MustCompile(`^[^:\s]+:[\s\S]+$`)

func confluenceRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderConfluence,
		DisplayName: "Confluence",
		InitialAccountFunc: func(c *coredata.Connector) (string, string, error) {
			siteURL, err := confluenceSiteURL(c)
			if err != nil {
				return "", "", err
			}

			name := strings.TrimPrefix(strings.TrimPrefix(siteURL, "https://"), "http://")

			return siteURL, name, nil
		},
		APIKey: &APIKeyConfig{
			Auth: APIKeyAuth{Mode: APIKeyAuthBasicUserPass},
			ExtraSettings: []ExtraSetting{
				{Key: "siteUrl", Label: "Site URL", Required: true},
			},
			KeyFormat: &KeyFormat{
				Pattern: confluenceKeyPattern,
				Example: "you@company.com:api_token",
			},
			CredentialPage: &CredentialPage{URL: "https://id.atlassian.com/manage-profile/security/api-tokens"},
		},
		BuildProbeURL: func(conn *coredata.Connector, _ Endpoints) (string, error) {
			siteURL, err := confluenceSiteURL(conn)
			if err != nil {
				return "", err
			}

			return siteURL + "/wiki/rest/api/user/current", nil
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			siteURL, err := confluenceSiteURL(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewConfluenceDriver(c, siteURL), nil
		},
	}
}

func confluenceSiteURL(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.ConfluenceConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read confluence connector settings: %w", err)
	}

	siteURL, err := normalizeSelfHostedBaseURL(s.SiteURL)
	if err != nil {
		return "", fmt.Errorf("cannot read confluence site url: %w", err)
	}

	return siteURL, nil
}
