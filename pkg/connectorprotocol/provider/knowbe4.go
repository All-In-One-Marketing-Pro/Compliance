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

// knowBe4Regions are the Reporting API hosts KnowBe4 runs, keyed by the
// region the customer picks. Empty means US.
var knowBe4Regions = map[string]string{
	"":   "us",
	"us": "us",
	"eu": "eu",
	"ca": "ca",
	"uk": "uk",
	"de": "de",
}

func knowBe4Registration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderKnowBe4,
		DisplayName: "KnowBe4",
		APIKey: &APIKeyConfig{
			Auth: APIKeyAuth{Mode: APIKeyAuthBearer},
			ExtraSettings: []ExtraSetting{
				{Key: "region", Label: "Region (us, eu, ca, uk or de)", Required: false},
			},
		},
		// The Reporting API host is region-specific, so both the probe and the
		// driver resolve it from the connector's settings.
		BuildProbeURL: func(conn *coredata.Connector, _ Endpoints) (string, error) {
			baseURL, err := knowBe4BaseURL(conn)
			if err != nil {
				return "", err
			}

			return baseURL + "/users?per_page=1", nil
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			baseURL, err := knowBe4BaseURL(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewKnowBe4Driver(c, baseURL), nil
		},
	}
}

func knowBe4BaseURL(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.KnowBe4ConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read knowbe4 connector settings: %w", err)
	}

	region, ok := knowBe4Regions[strings.ToLower(strings.TrimSpace(s.Region))]
	if !ok {
		return "", fmt.Errorf("cannot use knowbe4 region %q: must be one of us, eu, ca, uk or de", s.Region)
	}

	return "https://" + region + ".api.knowbe4.com/v1", nil
}
