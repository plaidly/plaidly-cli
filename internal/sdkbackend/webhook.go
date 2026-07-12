package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	plaidly "github.com/plaidly/plaidly-go"
	"github.com/plaidly/plaidly-go/generated/plaidlyapi"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func idempotencyEditors(key string) []plaidlyapi.RequestEditorFn {
	if key == "" {
		return nil
	}
	return []plaidlyapi.RequestEditorFn{
		func(_ context.Context, req *http.Request) error {
			req.Header.Set("Idempotency-Key", key)
			return nil
		},
	}
}

type WebhookBackend struct {
	client *plaidly.Client
	doer   Doer
}

func NewWebhookBackend(client *plaidly.Client, doer Doer) WebhookBackend {
	return WebhookBackend{client: client, doer: doer}
}

func (w WebhookBackend) Configure(ctx context.Context, in apiclient.ConfigureWebhookInput) (*apiclient.WebhookConfig, apiclient.Meta, error) {
	body := plaidlyapi.UpdateMerchantWebhookRequest{WebhookUrl: in.URL}
	resp, respBody, err := w.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return w.client.Raw().UpdateMerchantWebhook(ctx, body, idempotencyEditors(in.IdempotencyKey)...)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.Merchant
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	cfg := &apiclient.WebhookConfig{
		MerchantID: out.Id,
		Status:     "configured",
		UpdatedAt:  time.Now().UTC().Format(time.RFC3339),
	}
	if out.WebhookUrl != nil {
		cfg.URL = *out.WebhookUrl
	}
	return cfg, meta, nil
}

func (w WebhookBackend) Test(ctx context.Context, in apiclient.TestWebhookInput) (*apiclient.WebhookTestResult, apiclient.Meta, error) {
	resp, respBody, err := w.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return w.client.Raw().TestMerchantWebhookDelivery(ctx, idempotencyEditors(in.IdempotencyKey)...)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.WebhookTestDeliveryResult
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	result := &apiclient.WebhookTestResult{
		Delivered:   out.Delivered,
		AttemptedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if out.StatusCode != nil {
		result.StatusCode = int(*out.StatusCode)
	}
	if out.Message != nil {
		result.Message = *out.Message
	}
	return result, meta, nil
}
