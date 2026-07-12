package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	plaidly "github.com/plaidly/plaidly-go"
	"github.com/plaidly/plaidly-go/generated/plaidlyapi"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

type CredentialsBackend struct {
	client *plaidly.Client
	doer   Doer
}

func NewCredentialsBackend(client *plaidly.Client, doer Doer) CredentialsBackend {
	return CredentialsBackend{client: client, doer: doer}
}

func parseCredentialType(in string) (plaidlyapi.MerchantCredentialOperationRequestCredentialType, error) {
	switch in {
	case "api_key":
		return plaidlyapi.ApiKey, nil
	case "webhook_secret":
		return plaidlyapi.WebhookSecret, nil
	default:
		return "", apierror.Validation("type must be api_key or webhook_secret")
	}
}

func (c CredentialsBackend) Rotate(ctx context.Context, in apiclient.RotateCredentialInput) (*apiclient.RotatedCredential, apiclient.Meta, error) {
	ct, verr := parseCredentialType(in.Type)
	if verr != nil {
		return nil, apiclient.Meta{}, verr
	}
	body := plaidlyapi.MerchantCredentialOperationRequest{CredentialType: ct}
	resp, respBody, err := c.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().RotateMerchantCredential(ctx, body, idempotencyEditors(in.IdempotencyKey)...)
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
	secret := out.ApiKey
	if in.Type == "webhook_secret" && out.WebhookSecret != nil {
		secret = *out.WebhookSecret
	}
	rc := &apiclient.RotatedCredential{
		Type:      in.Type,
		Secret:    secret,
		RotatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	return rc, meta, nil
}

func (c CredentialsBackend) Revoke(ctx context.Context, in apiclient.RevokeCredentialInput) (*apiclient.Credential, apiclient.Meta, error) {
	ct, verr := parseCredentialType(in.Type)
	if verr != nil {
		return nil, apiclient.Meta{}, verr
	}
	body := plaidlyapi.MerchantCredentialOperationRequest{CredentialType: ct}
	resp, respBody, err := c.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().RevokeMerchantCredential(ctx, body, idempotencyEditors(in.IdempotencyKey)...)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}

	creds, statusMeta, serr := c.status(ctx)
	if serr != nil {
		return nil, statusMeta, serr
	}
	for i := range creds {
		if creds[i].Type == in.Type {
			return &creds[i], meta, nil
		}
	}
	return &apiclient.Credential{Type: in.Type}, meta, nil
}

func (c CredentialsBackend) List(ctx context.Context) ([]apiclient.Credential, apiclient.Meta, error) {
	return c.status(ctx)
}

func (c CredentialsBackend) status(ctx context.Context) ([]apiclient.Credential, apiclient.Meta, error) {
	resp, respBody, err := c.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().GetMerchantCredentialStatus(ctx)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.MerchantCredentialStatus
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}

	apiKeyCred := apiclient.Credential{
		Type:       "api_key",
		Configured: true,
		Masked:     out.ApiKeyPrefix,
		CreatedAt:  out.CreatedAt.Format(time.RFC3339),
	}
	if out.ApiKeyCreatedAt != nil {
		apiKeyCred.CreatedAt = out.ApiKeyCreatedAt.Format(time.RFC3339)
	}
	if out.ApiKeyLastRotatedAt != nil {
		apiKeyCred.LastRotatedAt = out.ApiKeyLastRotatedAt.Format(time.RFC3339)
	}
	if out.PreviousApiKeyExpiresAt != nil {
		apiKeyCred.PreviousExpiresAt = out.PreviousApiKeyExpiresAt.Format(time.RFC3339)
	}

	webhookCred := apiclient.Credential{
		Type:       "webhook_secret",
		Configured: out.WebhookSecretConfigured,
	}
	if out.WebhookSecretMask != nil {
		webhookCred.Masked = *out.WebhookSecretMask
	}
	if out.WebhookSecretLastRotatedAt != nil {
		webhookCred.LastRotatedAt = out.WebhookSecretLastRotatedAt.Format(time.RFC3339)
	}
	if out.PreviousWebhookSecretExpiresAt != nil {
		webhookCred.PreviousExpiresAt = out.PreviousWebhookSecretExpiresAt.Format(time.RFC3339)
	}

	return []apiclient.Credential{apiKeyCred, webhookCred}, meta, nil
}
