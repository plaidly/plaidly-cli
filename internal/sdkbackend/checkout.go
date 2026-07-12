package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"

	plaidly "github.com/plaidly/plaidly-go"
	"github.com/plaidly/plaidly-go/generated/plaidlyapi"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

type CheckoutCreateGetter struct {
	client *plaidly.Client
	doer   Doer
}

func NewCheckoutCreateGetter(client *plaidly.Client, doer Doer) CheckoutCreateGetter {
	return CheckoutCreateGetter{client: client, doer: doer}
}

func (c CheckoutCreateGetter) Create(ctx context.Context, in apiclient.CreateCheckoutInput) (*apiclient.Checkout, apiclient.Meta, error) {
	body := plaidlyapi.CreatePaymentSessionRequest{
		Amount:    in.Amount,
		ExpiresIn: in.ExpiresIn,
		PaymentMethod: &plaidlyapi.PaymentMethod{
			Chain:   in.PaymentMethod.Chain,
			Token:   in.PaymentMethod.Token,
			Network: in.PaymentMethod.Network,
		},
	}
	if in.Metadata != nil {
		md := map[string]interface{}(in.Metadata)
		body.Metadata = &md
	}
	var params *plaidlyapi.CreatePaymentSessionParams
	if in.IdempotencyKey != "" {
		params = &plaidlyapi.CreatePaymentSessionParams{IdempotencyKey: &in.IdempotencyKey}
	}
	resp, respBody, err := c.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().CreatePaymentSession(ctx, params, body)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.PaymentSession
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return convertCheckout(&out), meta, nil
}

func (c CheckoutCreateGetter) Get(ctx context.Context, id string) (*apiclient.Checkout, apiclient.Meta, error) {
	resp, respBody, err := c.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().GetPaymentSession(ctx, id)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.PaymentSession
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return convertCheckout(&out), meta, nil
}

type CheckoutSelecter struct {
	client *plaidly.Client
	doer   Doer
}

func NewCheckoutSelecter(client *plaidly.Client, doer Doer) CheckoutSelecter {
	return CheckoutSelecter{client: client, doer: doer}
}

func (c CheckoutSelecter) Select(ctx context.Context, in apiclient.SelectCheckoutInput) (*apiclient.Checkout, apiclient.Meta, error) {
	body := plaidlyapi.SelectPaymentMethodRequest{
		PaymentMethod: plaidlyapi.PaymentMethod{
			Chain:   in.PaymentMethod.Chain,
			Token:   in.PaymentMethod.Token,
			Network: in.PaymentMethod.Network,
		},
	}
	resp, respBody, err := c.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().SelectPaymentMethod(ctx, in.CheckoutID, body)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.PaymentSession
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return convertCheckout(&out), meta, nil
}

func convertCheckout(in *plaidlyapi.PaymentSession) *apiclient.Checkout {
	out := &apiclient.Checkout{
		ID:             in.SessionId,
		MerchantID:     in.MerchantId,
		Address:        in.Address,
		Status:         in.Status,
		ExpectedAmount: in.ExpectedAmount,
		PaymentMethod: apiclient.Asset{
			Chain:   in.PaymentMethod.Chain,
			Token:   in.PaymentMethod.Token,
			Network: in.PaymentMethod.Network,
		},
		Metadata:  map[string]any(in.Metadata),
		CreatedAt: in.CreatedAt,
		ExpiresAt: in.ExpiresAt,
		Demo:      in.Demo,
	}
	if in.Currency != nil {
		out.Currency = *in.Currency
	}
	if in.CompletedAt != nil {
		out.CompletedAt = *in.CompletedAt
	}
	return out
}
