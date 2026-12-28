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

// azureDevOpsKeyPattern asserts the `user:pat` shape: Azure DevOps accepts a
// personal access token as the password of an HTTP Basic credential and ignores
// the username, so the API-key form carries a throwaway username and the PAT.
var azureDevOpsKeyPattern = regexp.MustCompile(`^[^:\s]+:[\s\S]+$`)

var azureDevOpsOrganizationPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)

func azureDevOpsRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderAzureDevOps,
		DisplayName: "Azure DevOps",
		InitialAccountFunc: initialAccount(
			func(s coredata.AzureDevOpsConnectorSettings) string {
				return s.Organization
			},
		),
		APIKey: &APIKeyConfig{
			Auth: APIKeyAuth{Mode: APIKeyAuthBasicUserPass},
			ExtraSettings: []ExtraSetting{
				{Key: "organization", Label: "Organization", Required: true},
			},
			KeyFormat: &KeyFormat{
				Pattern: azureDevOpsKeyPattern,
				Example: "pat:your_personal_access_token",
			},
		},
		BuildProbeURL: func(conn *coredata.Connector, _ Endpoints) (string, error) {
			apiBase, err := azureDevOpsAPIBase(conn)
			if err != nil {
				return "", err
			}

			return apiBase + "/graph/users?api-version=7.1-preview.3", nil
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			apiBase, err := azureDevOpsAPIBase(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewAzureDevOpsDriver(c, apiBase), nil
		},
	}
}

func azureDevOpsAPIBase(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.AzureDevOpsConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read azure devops connector settings: %w", err)
	}

	org := strings.TrimSpace(s.Organization)
	if !azureDevOpsOrganizationPattern.MatchString(org) {
		return "", fmt.Errorf("cannot use azure devops organization %q: must be the organization name only", s.Organization)
	}

	return "https://dev.azure.com/" + org + "/_apis", nil
}
