package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"

	plaidly "github.com/plaidly/plaidly-go"
	"github.com/plaidly/plaidly-go/generated/plaidlyapi"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// PaymentMethodBackend implements the full PaymentMethodClient: List (real
// and stable since before this rewiring, via plaidly-go's generated client)
// plus PolicyGet/PolicyUpdate (newly real, via RESTClient since plaidly-go
// has no typed methods for GET/PUT /v1/me/payment_method_policy).
type PaymentMethodBackend struct {
	client *plaidly.Client
	doer   Doer
	rc     RESTClient
}

func NewPaymentMethodBackend(client *plaidly.Client, doer Doer, rc RESTClient) PaymentMethodBackend {
	return PaymentMethodBackend{client: client, doer: doer, rc: rc}
}

func (p PaymentMethodBackend) List(ctx context.Context) ([]apiclient.PaymentMethod, apiclient.Meta, error) {
	resp, body, err := p.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return p.client.Raw().ListPaymentMethods(ctx)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, body)
	}
	var out []plaidlyapi.PaymentMethodInfo
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	methods := make([]apiclient.PaymentMethod, 0, len(out))
	for _, m := range out {
		pm := apiclient.PaymentMethod{
			Chain:       m.Chain,
			Token:       m.Token,
			Network:     m.Network,
			Kind:        m.Kind,
			Decimals:    m.Decimals,
			DisplayName: m.DisplayName,
		}
		if m.MinAmount != nil {
			pm.MinAmount = *m.MinAmount
		}
		methods = append(methods, pm)
	}
	return methods, meta, nil
}

func (p PaymentMethodBackend) PolicyGet(ctx context.Context) (*apiclient.PaymentMethodPolicyState, apiclient.Meta, error) {
	return decodeInto[apiclient.PaymentMethodPolicyState](ctx, p.rc, true, http.MethodGet, "/v1/me/payment_method_policy", nil, "")
}

type updatePaymentMethodPolicyBody struct {
	Enabled []apiclient.PaymentMethodPolicyIdentity `json:"enabled"`
}

func (p PaymentMethodBackend) PolicyUpdate(ctx context.Context, in apiclient.UpdatePaymentMethodPolicyInput) (*apiclient.PaymentMethodPolicyState, apiclient.Meta, error) {
	enabled := in.Enabled
	if enabled == nil {
		enabled = []apiclient.PaymentMethodPolicyIdentity{}
	}
	body := updatePaymentMethodPolicyBody{Enabled: enabled}
	return decodeInto[apiclient.PaymentMethodPolicyState](ctx, p.rc, in.IdempotencyKey != "", http.MethodPut, "/v1/me/payment_method_policy", body, in.IdempotencyKey)
}
