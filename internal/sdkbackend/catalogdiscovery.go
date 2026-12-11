package sdkbackend

import (
	"context"
	"strconv"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// CatalogDiscoveryBackend implements CatalogDiscoveryClient against the
// real, public (no-auth) buyer-agent discovery endpoints:
// GET /v1/catalog/products, GET /v1/catalog/products/{id}, and
// POST /v1/catalog/prices/{price_id}/checkout-intent. Bonus scope beyond
// BDT-542/BDT-223's merchant-side CRUD — see DEPENDENCIES.md.
type CatalogDiscoveryBackend struct {
	rc RESTClient
}

func NewCatalogDiscoveryBackend(rc RESTClient) CatalogDiscoveryBackend {
	return CatalogDiscoveryBackend{rc: rc}
}

func (b CatalogDiscoveryBackend) ListProducts(ctx context.Context, in apiclient.ListCatalogProductsInput) (*apiclient.CatalogProductList, apiclient.Meta, error) {
	q := map[string]string{
		"merchant_id": in.MerchantID,
		"q":           in.Query,
		"cursor":      in.Cursor,
		"limit":       FormatLimit(in.Limit),
	}
	if in.Sandbox {
		q["sandbox"] = strconv.FormatBool(true)
	}
	return catalogGet[apiclient.CatalogProductList](ctx, b.rc, "/v1/catalog/products"+BuildQuery(q))
}

func (b CatalogDiscoveryBackend) GetProduct(ctx context.Context, productID string) (*apiclient.CatalogDiscoveryProduct, apiclient.Meta, error) {
	return catalogGet[apiclient.CatalogDiscoveryProduct](ctx, b.rc, "/v1/catalog/products/"+productID)
}

func (b CatalogDiscoveryBackend) ResolveCheckoutIntent(ctx context.Context, priceID string) (*apiclient.CatalogCheckoutIntent, apiclient.Meta, error) {
	return catalogCreate[apiclient.CatalogCheckoutIntent](ctx, b.rc, "/v1/catalog/prices/"+priceID+"/checkout-intent", nil, "")
}
