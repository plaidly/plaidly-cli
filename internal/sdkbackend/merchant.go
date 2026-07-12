package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"

	plaidly "github.com/plaidly/plaidly-go"
	"github.com/plaidly/plaidly-go/generated/plaidlyapi"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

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
	var out plaidlyapi.Merchant
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return convertMerchant(&out), meta, nil
}

func convertMerchant(in *plaidlyapi.Merchant) *apiclient.Merchant {
	out := &apiclient.Merchant{
		ID:        in.Id,
		Name:      in.Name,
		CreatedAt: in.CreatedAt,
	}
	if in.Email != nil {
		out.Email = *in.Email
	}
	if in.WebhookUrl != nil {
		out.WebhookURL = *in.WebhookUrl
	}
	if in.Sandbox != nil {
		if *in.Sandbox {
			out.Environment = "sandbox"
		} else {
			out.Environment = "production"
		}
	}
	return out
}

type MerchantRegisterer struct {
	client *plaidly.Client
	doer   Doer
}

func NewMerchantRegisterer(client *plaidly.Client, doer Doer) MerchantRegisterer {
	return MerchantRegisterer{client: client, doer: doer}
}

func (m MerchantRegisterer) Register(ctx context.Context, in apiclient.RegisterMerchantInput) (*apiclient.Merchant, apiclient.Meta, error) {
	if in.RegistrationIntentID == "" {
		return nil, apiclient.Meta{}, apierror.Validation("registration_intent_id is required: run merchant register-request-email then merchant register-confirm-email first")
	}

	pow, meta, err := m.requestProofOfWork(ctx, in.RegistrationIntentID)
	if err != nil {
		return nil, meta, err
	}

	var challengeID, nonce *string
	if pow.Required {
		if pow.Challenge == nil || pow.ChallengeId == nil || pow.Difficulty == nil {
			return nil, meta, apierror.Internal("proof-of-work required but the server did not return challenge fields")
		}
		solved := plaidly.SolveProofOfWork(*pow.Challenge, int(*pow.Difficulty))
		challengeID = pow.ChallengeId
		nonce = &solved
	}

	body := plaidlyapi.RegisterMerchantRequest{
		Name:                   in.Name,
		RegistrationIntentId:   &in.RegistrationIntentID,
		ProofOfWorkChallengeId: challengeID,
		ProofOfWorkNonce:       nonce,
	}
	if in.WebhookURL != "" {
		body.WebhookUrl = &in.WebhookURL
	}
	if in.IdempotencyKey != "" {
		body.IdempotencyKey = &in.IdempotencyKey
	}
	sandbox := in.Environment != "production"
	body.Sandbox = &sandbox

	resp, respBody, err := m.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return m.client.Raw().RegisterMerchant(ctx, body)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	regMeta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, regMeta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.Merchant
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, regMeta, apiInternalDecodeErr(err)
	}
	converted := convertMerchant(&out)
	converted.APIKey = out.ApiKey
	if out.WebhookSecret != nil {
		converted.WebhookSecret = *out.WebhookSecret
	}
	return converted, regMeta, nil
}

func (m MerchantRegisterer) requestProofOfWork(ctx context.Context, intentID string) (*plaidlyapi.RequestRegistrationProofOfWorkResponse, apiclient.Meta, error) {
	resp, body, err := m.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return m.client.Raw().RequestRegistrationProofOfWork(ctx, plaidlyapi.RequestRegistrationProofOfWorkRequest{RegistrationIntentId: intentID})
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, body)
	}
	var out plaidlyapi.RequestRegistrationProofOfWorkResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return &out, meta, nil
}
