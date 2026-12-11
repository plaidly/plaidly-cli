package mockbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// MerchantUpdateAdapter backs `merchant update` only: no real update
// endpoint exists (POST /v1/merchants creates, PUT /v1/me/webhook only
// updates the webhook URL, and there is no general PATCH /v1/me) — see
// DEPENDENCIES.md. Get and Register are both real now, implemented in
// sdkbackend.
type MerchantUpdateAdapter struct{ b *Backend }

func NewMerchantUpdateAdapter(b *Backend) MerchantUpdateAdapter { return MerchantUpdateAdapter{b} }

func (a MerchantUpdateAdapter) Update(ctx context.Context, in apiclient.UpdateMerchantInput) (*apiclient.Merchant, apiclient.Meta, error) {
	return a.b.updateMerchant(ctx, in)
}

func (b *Backend) updateMerchant(ctx context.Context, in apiclient.UpdateMerchantInput) (*apiclient.Merchant, apiclient.Meta, error) {
	m, err := withIdempotency(b, "merchant.update", in.IdempotencyKey, in, func() (apiclient.Merchant, error) {
		if b.st.Merchant == nil {
			return apiclient.Merchant{}, notFound("merchant")
		}
		if in.Name != nil {
			b.st.Merchant.Name = *in.Name
		}
		if in.Email != nil {
			b.st.Merchant.Email = *in.Email
		}
		if in.WebhookURL != nil {
			b.st.Merchant.WebhookURL = *in.WebhookURL
		}
		return *b.st.Merchant, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &m, b.meta(), nil
}
