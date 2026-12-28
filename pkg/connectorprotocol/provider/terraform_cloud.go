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

var terraformCloudOrganizationPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

func terraformCloudRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderTerraformCloud,
		DisplayName: "Terraform Cloud",
		InitialAccountFunc: initialAccount(
			func(s coredata.TerraformCloudConnectorSettings) string {
				return s.Organization
			},
		),
		Endpoints: Endpoints{
			APIBase: "https://app.terraform.io/api/v2",
		},
		APIKey: &APIKeyConfig{
			ExtraSettings: []ExtraSetting{
				{Key: "organization", Label: "Organization", Required: true},
			},
			CredentialPage: &CredentialPage{URL: "https://app.terraform.io/app/settings/tokens"},
		},
		BuildProbeURL: func(conn *coredata.Connector, ep Endpoints) (string, error) {
			org, err := terraformCloudOrganization(conn)
			if err != nil {
				return "", err
			}

			// A one-row page keeps the probe cheap while still validating the
			// organization name against the API.
			return ep.APIBase + "/organizations/" + org + "/organization-memberships?page[size]=1", nil
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			org, err := terraformCloudOrganization(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewTerraformCloudDriver(c, ep.APIBase, org), nil
		},
	}
}

func terraformCloudOrganization(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.TerraformCloudConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read terraform cloud connector settings: %w", err)
	}

	org := strings.TrimSpace(s.Organization)
	if !terraformCloudOrganizationPattern.MatchString(org) {
		return "", fmt.Errorf("cannot use terraform cloud organization %q: must be the organization name only", s.Organization)
	}

	return org, nil
}
