package sdkbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// PlanBackend implements PlanClient against the real, authenticated
// /v1/plans endpoints.
type PlanBackend struct {
	rc RESTClient
}

func NewPlanBackend(rc RESTClient) PlanBackend {
	return PlanBackend{rc: rc}
}

type createPlanBody struct {
	ProductID   string         `json:"product_id"`
	Name        string         `json:"name"`
	Slug        string         `json:"slug"`
	Entitlement map[string]any `json:"entitlement,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

func (b PlanBackend) Create(ctx context.Context, in apiclient.CreatePlanInput) (*apiclient.Plan, apiclient.Meta, error) {
	body := createPlanBody{ProductID: in.ProductID, Name: in.Name, Slug: in.Slug, Entitlement: in.Entitlement, Metadata: in.Metadata}
	return catalogCreate[apiclient.Plan](ctx, b.rc, "/v1/plans", body, in.IdempotencyKey)
}

func (b PlanBackend) Get(ctx context.Context, id string) (*apiclient.Plan, apiclient.Meta, error) {
	return catalogGet[apiclient.Plan](ctx, b.rc, "/v1/plans/"+id)
}

type patchPlanBody struct {
	Name        *string        `json:"name,omitempty"`
	Slug        *string        `json:"slug,omitempty"`
	Entitlement map[string]any `json:"entitlement,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

func (b PlanBackend) Update(ctx context.Context, in apiclient.UpdatePlanInput) (*apiclient.Plan, apiclient.Meta, error) {
	body := patchPlanBody{Name: in.Name, Slug: in.Slug, Entitlement: in.Entitlement, Metadata: in.Metadata}
	return catalogPatch[apiclient.Plan](ctx, b.rc, "/v1/plans/"+in.ID, body, in.IdempotencyKey)
}

func (b PlanBackend) Delete(ctx context.Context, in apiclient.ResourceIDInput) (apiclient.Meta, error) {
	return catalogDelete(ctx, b.rc, "/v1/plans/"+in.ID, in.IdempotencyKey)
}

func (b PlanBackend) List(ctx context.Context, productID string, in apiclient.CatalogListInput) (*apiclient.PlanList, apiclient.Meta, error) {
	return catalogList[apiclient.PlanList](ctx, b.rc, "/v1/plans", in, map[string]string{"product_id": productID})
}

func (b PlanBackend) Publish(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Plan, apiclient.Meta, error) {
	return catalogTransition[apiclient.Plan](ctx, b.rc, "/v1/plans/"+in.ID+"/publish", in.IdempotencyKey)
}

func (b PlanBackend) Archive(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Plan, apiclient.Meta, error) {
	return catalogTransition[apiclient.Plan](ctx, b.rc, "/v1/plans/"+in.ID+"/archive", in.IdempotencyKey)
}
