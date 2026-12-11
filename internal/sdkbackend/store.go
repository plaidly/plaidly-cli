package sdkbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// StoreBackend implements StoreClient against the real, authenticated
// /v1/stores endpoints.
type StoreBackend struct {
	rc RESTClient
}

func NewStoreBackend(rc RESTClient) StoreBackend {
	return StoreBackend{rc: rc}
}

type createStoreBody struct {
	Name        string         `json:"name"`
	Slug        string         `json:"slug"`
	Description string         `json:"description,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

func (b StoreBackend) Create(ctx context.Context, in apiclient.CreateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	body := createStoreBody{Name: in.Name, Slug: in.Slug, Description: in.Description, Metadata: in.Metadata}
	return catalogCreate[apiclient.Store](ctx, b.rc, "/v1/stores", body, in.IdempotencyKey)
}

func (b StoreBackend) Get(ctx context.Context, id string) (*apiclient.Store, apiclient.Meta, error) {
	return catalogGet[apiclient.Store](ctx, b.rc, "/v1/stores/"+id)
}

type patchStoreBody struct {
	Name        *string        `json:"name,omitempty"`
	Slug        *string        `json:"slug,omitempty"`
	Description *string        `json:"description,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

func (b StoreBackend) Update(ctx context.Context, in apiclient.UpdateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	body := patchStoreBody{Name: in.Name, Slug: in.Slug, Description: in.Description, Metadata: in.Metadata}
	return catalogPatch[apiclient.Store](ctx, b.rc, "/v1/stores/"+in.ID, body, in.IdempotencyKey)
}

func (b StoreBackend) Delete(ctx context.Context, in apiclient.ResourceIDInput) (apiclient.Meta, error) {
	return catalogDelete(ctx, b.rc, "/v1/stores/"+in.ID, in.IdempotencyKey)
}

func (b StoreBackend) List(ctx context.Context, in apiclient.CatalogListInput) (*apiclient.StoreList, apiclient.Meta, error) {
	return catalogList[apiclient.StoreList](ctx, b.rc, "/v1/stores", in, nil)
}

func (b StoreBackend) Publish(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Store, apiclient.Meta, error) {
	return catalogTransition[apiclient.Store](ctx, b.rc, "/v1/stores/"+in.ID+"/publish", in.IdempotencyKey)
}

func (b StoreBackend) Archive(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Store, apiclient.Meta, error) {
	return catalogTransition[apiclient.Store](ctx, b.rc, "/v1/stores/"+in.ID+"/archive", in.IdempotencyKey)
}
