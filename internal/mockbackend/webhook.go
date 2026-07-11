package mockbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

type WebhookAdapter struct{ b *Backend }

func NewWebhookAdapter(b *Backend) WebhookAdapter { return WebhookAdapter{b} }

func (a WebhookAdapter) Configure(ctx context.Context, in apiclient.ConfigureWebhookInput) (*apiclient.WebhookConfig, apiclient.Meta, error) {
	return a.b.configureWebhook(ctx, in)
}

func (a WebhookAdapter) Test(ctx context.Context, in apiclient.TestWebhookInput) (*apiclient.WebhookTestResult, apiclient.Meta, error) {
	return a.b.testWebhook(ctx, in)
}

func (b *Backend) configureWebhook(ctx context.Context, in apiclient.ConfigureWebhookInput) (*apiclient.WebhookConfig, apiclient.Meta, error) {
	cfg, err := withIdempotency(b, "webhook.configure", in.IdempotencyKey, in, func() (apiclient.WebhookConfig, error) {
		now := b.now().Format(rfc3339)
		cfg := apiclient.WebhookConfig{
			MerchantID: merchantIDOrSeed(b),
			URL:        in.URL,
			Status:     "configured",
			UpdatedAt:  now,
		}
		b.st.Webhook = &cfg
		if b.st.Merchant != nil {
			b.st.Merchant.WebhookURL = in.URL
			b.st.Merchant.UpdatedAt = now
		}
		return cfg, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &cfg, b.meta(), nil
}

func (b *Backend) testWebhook(ctx context.Context, in apiclient.TestWebhookInput) (*apiclient.WebhookTestResult, apiclient.Meta, error) {
	res, err := withIdempotency(b, "webhook.test", in.IdempotencyKey, in, func() (apiclient.WebhookTestResult, error) {
		if b.st.Webhook == nil {
			return apiclient.WebhookTestResult{}, notFound("webhook configuration")
		}
		return apiclient.WebhookTestResult{
			Delivered:   true,
			StatusCode:  200,
			AttemptedAt: b.now().Format(rfc3339),
			Message:     "mock delivery to " + b.st.Webhook.URL + " succeeded",
		}, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &res, b.meta(), nil
}

func merchantIDOrSeed(b *Backend) string {
	if b.st.Merchant != nil {
		return b.st.Merchant.ID
	}
	return "merchant_unregistered"
}
