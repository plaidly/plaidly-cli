package sdkbackend

import (
	"context"
	"net/http"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// WebhookBackend implements WebhookClient against the real, authenticated
// endpoints: PUT /v1/me/webhook and POST /v1/me/webhook/test.
type WebhookBackend struct {
	rc RESTClient
}

func NewWebhookBackend(rc RESTClient) WebhookBackend {
	return WebhookBackend{rc: rc}
}

type updateMerchantWebhookBody struct {
	WebhookURL string `json:"webhook_url"`
}

func (b WebhookBackend) Configure(ctx context.Context, in apiclient.ConfigureWebhookInput) (*apiclient.Merchant, apiclient.Meta, error) {
	body := updateMerchantWebhookBody{WebhookURL: in.URL}
	m, meta, err := decodeInto[wireMerchant](ctx, b.rc, in.IdempotencyKey != "", http.MethodPut, "/v1/me/webhook", body, in.IdempotencyKey)
	if err != nil {
		return nil, meta, err
	}
	return m.toAPIClient(false), meta, nil
}

func (b WebhookBackend) Test(ctx context.Context, in apiclient.TestWebhookInput) (*apiclient.WebhookTestResult, apiclient.Meta, error) {
	return decodeInto[apiclient.WebhookTestResult](ctx, b.rc, in.IdempotencyKey != "", http.MethodPost, "/v1/me/webhook/test", nil, in.IdempotencyKey)
}
