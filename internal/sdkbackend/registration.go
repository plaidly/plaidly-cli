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

type RegistrationClient struct {
	client *plaidly.Client
	doer   Doer
}

func NewRegistrationClient(client *plaidly.Client, doer Doer) RegistrationClient {
	return RegistrationClient{client: client, doer: doer}
}

func (r RegistrationClient) RequestEmail(ctx context.Context, in apiclient.RequestEmailVerificationInput) (*apiclient.EmailVerificationIntent, apiclient.Meta, error) {
	body := plaidlyapi.RequestEmailVerificationRequest{Email: in.Email}
	if in.InvitationToken != "" {
		body.InvitationToken = &in.InvitationToken
	}
	resp, respBody, err := r.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return r.client.Raw().RequestEmailVerification(ctx, body)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.RequestEmailVerificationResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return &apiclient.EmailVerificationIntent{
		RegistrationIntentID: out.RegistrationIntentId,
		ExpiresAt:            out.ExpiresAt.Format(time.RFC3339),
	}, meta, nil
}

func (r RegistrationClient) ConfirmEmail(ctx context.Context, in apiclient.ConfirmEmailVerificationInput) (*apiclient.EmailVerificationConfirmation, apiclient.Meta, error) {
	body := plaidlyapi.ConfirmEmailVerificationRequest{
		RegistrationIntentId: in.RegistrationIntentID,
		Code:                 in.Code,
	}
	resp, respBody, err := r.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return r.client.Raw().ConfirmEmailVerification(ctx, body)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.ConfirmEmailVerificationResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return &apiclient.EmailVerificationConfirmation{
		RegistrationIntentID: out.RegistrationIntentId,
		Verified:             out.Verified,
	}, meta, nil
}
