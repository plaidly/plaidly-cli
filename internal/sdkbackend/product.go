package sdkbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// ProductBackend implements ProductClient against the real, authenticated
// /v1/products endpoints.
type ProductBackend struct {
	rc RESTClient
}

func NewProductBackend(rc RESTClient) ProductBackend {
	return ProductBackend{rc: rc}
}

type createProductBody struct {
	StoreID         string         `json:"store_id"`
	Name            string         `json:"name"`
	Slug            string         `json:"slug"`
	FulfillmentType string         `json:"fulfillment_type"`
	Description     string         `json:"description,omitempty"`
	Metadata        map[string]any `json:"metadata,omitempty"`
}

func (b ProductBackend) Create(ctx context.Context, in apiclient.CreateProductInput) (*apiclient.Product, apiclient.Meta, error) {
	body := createProductBody{
		StoreID:         in.StoreID,
		Name:            in.Name,
		Slug:            in.Slug,
		FulfillmentType: in.FulfillmentType,
		Description:     in.Description,
		Metadata:        in.Metadata,
	}
	return catalogCreate[apiclient.Product](ctx, b.rc, "/v1/products", body, in.IdempotencyKey)
}

func (b ProductBackend) Get(ctx context.Context, id string) (*apiclient.Product, apiclient.Meta, error) {
	return catalogGet[apiclient.Product](ctx, b.rc, "/v1/products/"+id)
}

type patchProductBody struct {
	Name            *string        `json:"name,omitempty"`
	Slug            *string        `json:"slug,omitempty"`
	FulfillmentType *string        `json:"fulfillment_type,omitempty"`
	Description     *string        `json:"description,omitempty"`
	Metadata        map[string]any `json:"metadata,omitempty"`
}

func (b ProductBackend) Update(ctx context.Context, in apiclient.UpdateProductInput) (*apiclient.Product, apiclient.Meta, error) {
	body := patchProductBody{
		Name:            in.Name,
		Slug:            in.Slug,
		FulfillmentType: in.FulfillmentType,
		Description:     in.Description,
		Metadata:        in.Metadata,
	}
	return catalogPatch[apiclient.Product](ctx, b.rc, "/v1/products/"+in.ID, body, in.IdempotencyKey)
}

func (b ProductBackend) Delete(ctx context.Context, in apiclient.ResourceIDInput) (apiclient.Meta, error) {
	return catalogDelete(ctx, b.rc, "/v1/products/"+in.ID, in.IdempotencyKey)
}

func (b ProductBackend) List(ctx context.Context, storeID string, in apiclient.CatalogListInput) (*apiclient.ProductList, apiclient.Meta, error) {
	return catalogList[apiclient.ProductList](ctx, b.rc, "/v1/products", in, map[string]string{"store_id": storeID})
}

func (b ProductBackend) Publish(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Product, apiclient.Meta, error) {
	return catalogTransition[apiclient.Product](ctx, b.rc, "/v1/products/"+in.ID+"/publish", in.IdempotencyKey)
}

func (b ProductBackend) Archive(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Product, apiclient.Meta, error) {
	return catalogTransition[apiclient.Product](ctx, b.rc, "/v1/products/"+in.ID+"/archive", in.IdempotencyKey)
}
