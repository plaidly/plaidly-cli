package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"

	plaidly "github.com/plaidly/plaidly-go"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// wireMerchant mirrors the real Merchant schema field-for-field (see
// api/openapi.yaml on plaidly-api). It is decoded directly from the raw
// response body rather than through plaidly-go's generated
// plaidlyapi.Merchant type, which is stale relative to the real API: it is
// missing sandbox, previous_api_key_expires_at, and
// previous_webhook_secret_expires_at entirely (a second, narrower staleness
// gap in plaidly-go beyond the missing-methods gap documented in
// DEPENDENCIES.md) — decoding into it would silently drop those fields.
type wireMerchant struct {
	ID                             string `json:"id"`
	Name                           string `json:"name"`
	Sandbox                        bool   `json:"sandbox"`
	Email                          string `json:"email"`
	APIKey                         string `json:"api_key"`
	WebhookURL                     string `json:"webhook_url"`
	WebhookSecret                  string `json:"webhook_secret"`
	PreviousAPIKeyExpiresAt        string `json:"previous_api_key_expires_at"`
	PreviousWebhookSecretExpiresAt string `json:"previous_webhook_secret_expires_at"`
	RateLimitPerMinute             int64  `json:"rate_limit_per_minute"`
	CreatedAt                      string `json:"created_at"`
}

// toAPIClient converts the wire shape into apiclient.Merchant.
// includeSecrets controls whether the one-time api_key/webhook_secret
// values are carried through: true only for the register and
// credentials-rotate responses, where they are the intentional payload;
// false everywhere else (get, revoke, webhook configure), matching the
// existing convention that this CLI never echoes a secret back on a
// non-issuing call even though the wire shape always carries one.
func (m wireMerchant) toAPIClient(includeSecrets bool) *apiclient.Merchant {
	out := &apiclient.Merchant{
		ID:                             m.ID,
		Name:                           m.Name,
		Sandbox:                        m.Sandbox,
		Email:                          m.Email,
		WebhookURL:                     m.WebhookURL,
		PreviousAPIKeyExpiresAt:        m.PreviousAPIKeyExpiresAt,
		PreviousWebhookSecretExpiresAt: m.PreviousWebhookSecretExpiresAt,
		RateLimitPerMinute:             m.RateLimitPerMinute,
		CreatedAt:                      m.CreatedAt,
	}
	if includeSecrets {
		out.APIKey = m.APIKey
		out.WebhookSecret = m.WebhookSecret
	}
	return out
}

type MerchantGetter struct {
	client *plaidly.Client
	doer   Doer
}

func NewMerchantGetter(client *plaidly.Client, doer Doer) MerchantGetter {
	return MerchantGetter{client: client, doer: doer}
}

func (m MerchantGetter) Get(ctx context.Context) (*apiclient.Merchant, apiclient.Meta, error) {
	resp, body, err := m.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return m.client.Raw().GetMe(ctx)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, body)
	}
	var out wireMerchant
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return out.toAPIClient(false), meta, nil
}

// MerchantRegisterBackend implements the "finalize" step of registration,
// POST /v1/merchants. Public for sandbox onboarding (security: [] in the
// real spec) — it does not require an API key, unlike Get above — so it is
// wired through RESTClient directly rather than plaidly-go's Client (which
// also has no typed method for the new BDT-542 request/response shape:
// plaidly-go's RegisterMerchant still targets the pre-BDT-542 contract).
type MerchantRegisterBackend struct {
	rc RESTClient
}

func NewMerchantRegisterBackend(rc RESTClient) MerchantRegisterBackend {
	return MerchantRegisterBackend{rc: rc}
}

type registerMerchantBody struct {
	Name                   string `json:"name"`
	Sandbox                bool   `json:"sandbox,omitempty"`
	WebhookURL             string `json:"webhook_url,omitempty"`
	RegistrationIntentID   string `json:"registration_intent_id,omitempty"`
	ProofOfWorkChallengeID string `json:"proof_of_work_challenge_id,omitempty"`
	ProofOfWorkNonce       string `json:"proof_of_work_nonce,omitempty"`
}

func (b MerchantRegisterBackend) Register(ctx context.Context, in apiclient.RegisterMerchantInput) (*apiclient.Merchant, apiclient.Meta, error) {
	body := registerMerchantBody{
		Name:                   in.Name,
		Sandbox:                in.Sandbox,
		WebhookURL:             in.WebhookURL,
		RegistrationIntentID:   in.RegistrationIntentID,
		ProofOfWorkChallengeID: in.ProofOfWorkChallengeID,
		ProofOfWorkNonce:       in.ProofOfWorkNonce,
	}
	m, meta, err := decodeInto[wireMerchant](ctx, b.rc, in.IdempotencyKey != "", http.MethodPost, "/v1/merchants", body, in.IdempotencyKey)
	if err != nil {
		return nil, meta, err
	}
	return m.toAPIClient(true), meta, nil
}
