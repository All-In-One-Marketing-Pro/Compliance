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
	"strings"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/coredata"
)

func buildkiteRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderBuildkite,
		DisplayName: "Buildkite",
		InitialAccountFunc: initialAccount(
			func(s coredata.BuildkiteConnectorSettings) string {
				return s.Organization
			},
		),
		Endpoints: Endpoints{
			APIBase: "https://api.buildkite.com/v2",
		},
		APIKey: &APIKeyConfig{
			ExtraSettings: []ExtraSetting{
				{Key: "organization", Label: "Organization slug", Required: true},
			},
			CredentialPage: &CredentialPage{URL: "https://buildkite.com/user/api-access-tokens"},
		},
		BuildProbeURL: func(conn *coredata.Connector, ep Endpoints) (string, error) {
			slug, err := buildkiteOrganization(conn)
			if err != nil {
				return "", err
			}

			return ep.APIBase + "/organizations/" + slug + "/members?per_page=1", nil
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			slug, err := buildkiteOrganization(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewBuildkiteDriver(c, ep.APIBase, slug), nil
		},
	}
}

func buildkiteOrganization(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.BuildkiteConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read buildkite connector settings: %w", err)
	}

	slug := strings.TrimSpace(s.Organization)
	if !freshworksDomainPattern.MatchString(slug) {
		return "", fmt.Errorf("cannot use buildkite organization %q: must be the organization slug only", s.Organization)
	}

	return slug, nil
}
