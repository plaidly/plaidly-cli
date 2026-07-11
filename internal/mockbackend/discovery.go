package mockbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

type DiscoveryAdapter struct {
	b       *Backend
	baseURL string
}

func NewDiscoveryAdapter(b *Backend, baseURL string) DiscoveryAdapter {
	return DiscoveryAdapter{b: b, baseURL: baseURL}
}

func (a DiscoveryAdapter) Discover(ctx context.Context) (*apiclient.DiscoveryDocument, apiclient.Meta, error) {
	doc := &apiclient.DiscoveryDocument{
		OpenAPIURL:   a.baseURL + "/openapi.json",
		BaseURL:      a.baseURL,
		AuthScheme:   "X-API-Key header",
		Environments: []string{"sandbox", "production"},
		DocsURL:      "https://docs.plaidly.io",
	}
	return doc, a.b.meta(), nil
}
