package sdkbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// PriceBackend implements PriceClient against the real, authenticated
// /v1/prices endpoints.
type PriceBackend struct {
	rc RESTClient
}

func NewPriceBackend(rc RESTClient) PriceBackend {
	return PriceBackend{rc: rc}
}

type createPriceBody struct {
	PlanID                string         `json:"plan_id"`
	AmountSubunits        string         `json:"amount_subunits"`
	CurrencyOrToken       string         `json:"currency_or_token"`
	AllowedPaymentMethods []string       `json:"allowed_payment_methods,omitempty"`
	Metadata              map[string]any `json:"metadata,omitempty"`
}

func (b PriceBackend) Create(ctx context.Context, in apiclient.CreatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	body := createPriceBody{
		PlanID:                in.PlanID,
		AmountSubunits:        in.AmountSubunits,
		CurrencyOrToken:       in.CurrencyOrToken,
		AllowedPaymentMethods: in.AllowedPaymentMethods,
		Metadata:              in.Metadata,
	}
	return catalogCreate[apiclient.Price](ctx, b.rc, "/v1/prices", body, in.IdempotencyKey)
}

func (b PriceBackend) Get(ctx context.Context, id string) (*apiclient.Price, apiclient.Meta, error) {
	return catalogGet[apiclient.Price](ctx, b.rc, "/v1/prices/"+id)
}

type patchPriceBody struct {
	AmountSubunits        *string        `json:"amount_subunits,omitempty"`
	CurrencyOrToken       *string        `json:"currency_or_token,omitempty"`
	AllowedPaymentMethods []string       `json:"allowed_payment_methods,omitempty"`
	Metadata              map[string]any `json:"metadata,omitempty"`
}

func (b PriceBackend) Update(ctx context.Context, in apiclient.UpdatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	body := patchPriceBody{AmountSubunits: in.AmountSubunits, CurrencyOrToken: in.CurrencyOrToken, Metadata: in.Metadata}
	if in.AllowedPaymentMethodsSet {
		body.AllowedPaymentMethods = in.AllowedPaymentMethods
		if body.AllowedPaymentMethods == nil {
			body.AllowedPaymentMethods = []string{}
		}
	}
	return catalogPatch[apiclient.Price](ctx, b.rc, "/v1/prices/"+in.ID, body, in.IdempotencyKey)
}

func (b PriceBackend) Delete(ctx context.Context, in apiclient.ResourceIDInput) (apiclient.Meta, error) {
	return catalogDelete(ctx, b.rc, "/v1/prices/"+in.ID, in.IdempotencyKey)
}

func (b PriceBackend) List(ctx context.Context, planID string, in apiclient.CatalogListInput) (*apiclient.PriceList, apiclient.Meta, error) {
	return catalogList[apiclient.PriceList](ctx, b.rc, "/v1/prices", in, map[string]string{"plan_id": planID})
}

func (b PriceBackend) Publish(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Price, apiclient.Meta, error) {
	return catalogTransition[apiclient.Price](ctx, b.rc, "/v1/prices/"+in.ID+"/publish", in.IdempotencyKey)
}

func (b PriceBackend) Archive(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Price, apiclient.Meta, error) {
	return catalogTransition[apiclient.Price](ctx, b.rc, "/v1/prices/"+in.ID+"/archive", in.IdempotencyKey)
}
