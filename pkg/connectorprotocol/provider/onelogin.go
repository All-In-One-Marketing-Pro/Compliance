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

// oneLoginRegions maps the region setting to the API host prefix. Empty means
// the US region.
var oneLoginRegions = map[string]string{
	"":   "us",
	"us": "us",
	"eu": "eu",
}

func oneLoginRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderOneLogin,
		DisplayName: "OneLogin",
		ClientCredentials: &ClientCredentialsConfig{
			ExtraSettings: []ExtraSetting{
				{Key: "region", Label: "Region (us or eu)", Required: false},
			},
			TokenURL: oneLoginTokenURL,
		},
		// The API host follows the region setting, so the probe is derived
		// from the connector's settings rather than a static URL.
		BuildProbeURL: func(conn *coredata.Connector, _ Endpoints) (string, error) {
			baseURL, err := oneLoginAPIBaseURL(conn)
			if err != nil {
				return "", err
			}

			return baseURL + "/users?limit=1", nil
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			baseURL, err := oneLoginAPIBaseURL(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewOneLoginDriver(c, baseURL), nil
		},
	}
}

func oneLoginRegion(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.OneLoginConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read onelogin connector settings: %w", err)
	}

	region, ok := oneLoginRegions[strings.ToLower(strings.TrimSpace(s.Region))]
	if !ok {
		return "", fmt.Errorf("cannot use onelogin region %q: must be us or eu", s.Region)
	}

	return region, nil
}

func oneLoginTokenURL(conn *coredata.Connector) (string, error) {
	region, err := oneLoginRegion(conn)
	if err != nil {
		return "", err
	}

	return "https://api." + region + ".onelogin.com/auth/oauth2/v2/token", nil
}

func oneLoginAPIBaseURL(conn *coredata.Connector) (string, error) {
	region, err := oneLoginRegion(conn)
	if err != nil {
		return "", err
	}

	return "https://api." + region + ".onelogin.com/api/2", nil
}
