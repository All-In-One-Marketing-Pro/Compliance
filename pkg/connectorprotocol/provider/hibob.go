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
	"net/http"
	"regexp"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview/drivers"
	"go.probo.inc/probo/pkg/coredata"
)

// hibobKeyPattern asserts the `service_user_id:service_user_token` shape: the
// Bob API authenticates with HTTP Basic where the username is the API service
// user ID and the password is its token.
var hibobKeyPattern = regexp.MustCompile(`^[^:\s]+:[\s\S]+$`)

func hiBobRegistration() *Registration {
	return &Registration{
		Provider:    coredata.ConnectorProviderHiBob,
		DisplayName: "HiBob",
		Endpoints: Endpoints{
			APIBase: "https://api.hibob.com/v1",
		},
		APIKey: &APIKeyConfig{
			Auth: APIKeyAuth{Mode: APIKeyAuthBasicUserPass},
			KeyFormat: &KeyFormat{
				Pattern: hibobKeyPattern,
				Example: "service-user-id:service-user-token",
			},
		},
		// The employee search is a POST, so the connection check cannot be the
		// framework's plain GET.
		Probe: func(ctx context.Context, c *http.Client, _ *coredata.Connector, ep Endpoints) error {
			return probePOSTJSON(
				ctx,
				c,
				ep.APIBase+"/people/search",
				map[string]any{"fields": []string{"root.id"}},
				nil,
			)
		},
		NewDriver: func(_ context.Context, c *http.Client, _ *coredata.Connector, _ *log.Logger, ep Endpoints) (drivers.Driver, error) {
			return drivers.NewHiBobDriver(c, ep.APIBase), nil
		},
	}
}
