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

func splunkRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderSplunk,
		DisplayName: "Splunk",
		InitialAccountFunc: func(c *coredata.Connector) (string, string, error) {
			baseURL, err := splunkBaseURL(c)
			if err != nil {
				return "", "", err
			}

			name := strings.TrimPrefix(strings.TrimPrefix(baseURL, "https://"), "http://")

			return baseURL, name, nil
		},
		APIKey: &APIKeyConfig{
			Auth: APIKeyAuth{Mode: APIKeyAuthBearer},
			ExtraSettings: []ExtraSetting{
				{Key: "baseUrl", Label: "Splunk management URL", Required: true},
			},
		},
		BuildProbeURL: func(conn *coredata.Connector, _ Endpoints) (string, error) {
			baseURL, err := splunkBaseURL(conn)
			if err != nil {
				return "", err
			}

			return baseURL + "/services/authentication/users?output=json&count=1", nil
		},
		NewDriver: func(_ context.Context, c *http.Client, conn *coredata.Connector, _ *log.Logger, _ Endpoints) (drivers.Driver, error) {
			baseURL, err := splunkBaseURL(conn)
			if err != nil {
				return nil, err
			}

			return drivers.NewSplunkDriver(c, baseURL), nil
		},
	}
}

// splunkBaseURL normalizes the customer's Splunk management endpoint, e.g.
// https://acme.splunkcloud.com:8089 or https://splunk.acme.com:8089.
func splunkBaseURL(conn *coredata.Connector) (string, error) {
	s, err := coredata.ConnectorSettings[coredata.SplunkConnectorSettings](conn)
	if err != nil {
		return "", fmt.Errorf("cannot read splunk connector settings: %w", err)
	}

	baseURL, err := normalizeSelfHostedBaseURL(s.BaseURL)
	if err != nil {
		return "", fmt.Errorf("cannot read splunk base url: %w", err)
	}

	return baseURL, nil
}
