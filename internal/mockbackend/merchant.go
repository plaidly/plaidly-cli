package mockbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

type MerchantAdapter struct{ b *Backend }

func NewMerchantAdapter(b *Backend) MerchantAdapter { return MerchantAdapter{b} }

func (a MerchantAdapter) Register(ctx context.Context, in apiclient.RegisterMerchantInput) (*apiclient.Merchant, apiclient.Meta, error) {
	return a.b.registerMerchant(ctx, in)
}

func (a MerchantAdapter) Get(ctx context.Context) (*apiclient.Merchant, apiclient.Meta, error) {
	return a.b.getMerchant(ctx)
}

func (a MerchantAdapter) Update(ctx context.Context, in apiclient.UpdateMerchantInput) (*apiclient.Merchant, apiclient.Meta, error) {
	return a.b.updateMerchant(ctx, in)
}

func (b *Backend) registerMerchant(ctx context.Context, in apiclient.RegisterMerchantInput) (*apiclient.Merchant, apiclient.Meta, error) {
	m, err := withIdempotency(b, "merchant.register", in.IdempotencyKey, in, func() (apiclient.Merchant, error) {
		now := b.now().Format(rfc3339)
		id := "merchant_" + b.newID()
		env := in.Environment
		if env == "" {
			env = "sandbox"
		}
		merchant := apiclient.Merchant{
			ID:            id,
			Name:          in.Name,
			Email:         in.Email,
			Environment:   env,
			WebhookURL:    in.WebhookURL,
			Status:        "active",
			CreatedAt:     now,
			UpdatedAt:     now,
			APIKey:        "sk_sandbox_" + b.newID(),
			WebhookSecret: "whsec_" + b.newID(),
		}
		stored := merchant
		stored.APIKey = ""
		stored.WebhookSecret = ""
		b.st.Merchant = &stored
		return merchant, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &m, b.meta(), nil
}

func (b *Backend) getMerchant(ctx context.Context) (*apiclient.Merchant, apiclient.Meta, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.st.Merchant == nil {
		return nil, apiclient.Meta{}, notFound("merchant")
	}
	out := *b.st.Merchant
	return &out, b.meta(), nil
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
		b.st.Merchant.UpdatedAt = b.now().Format(rfc3339)
		return *b.st.Merchant, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &m, b.meta(), nil
}
