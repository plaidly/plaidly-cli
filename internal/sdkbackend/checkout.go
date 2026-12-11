package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"

	plaidly "github.com/plaidly/plaidly-go"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

type CheckoutCreateGetter struct {
	client *plaidly.Client
	doer   Doer
}

func NewCheckoutCreateGetter(client *plaidly.Client, doer Doer) CheckoutCreateGetter {
	return CheckoutCreateGetter{client: client, doer: doer}
}

type wirePaymentMethod struct {
	MethodID int64  `json:"methodID"`
	Chain    string `json:"chain"`
	Token    string `json:"token"`
	Network  string `json:"network"`
}

type createPaymentSessionBody struct {
	Amount         float64             `json:"amount"`
	ExpiresIn      string              `json:"expires_in"`
	PaymentMethod  *wirePaymentMethod  `json:"paymentMethod,omitempty"`
	PaymentMethods []wirePaymentMethod `json:"paymentMethods,omitempty"`
	Metadata       map[string]any      `json:"metadata,omitempty"`
}

func (c CheckoutCreateGetter) Create(ctx context.Context, in apiclient.CreateCheckoutInput) (*apiclient.Checkout, apiclient.Meta, error) {
	hasSingle := in.PaymentMethod != nil
	hasCandidates := len(in.PaymentMethods) > 0
	if hasSingle == hasCandidates {
		return nil, apiclient.Meta{}, apierror.Usage("checkout create requires exactly one of a single payment method or a candidate set")
	}

	body := createPaymentSessionBody{Amount: in.Amount, ExpiresIn: in.ExpiresIn, Metadata: in.Metadata}
	if hasSingle {
		body.PaymentMethod = &wirePaymentMethod{
			MethodID: in.PaymentMethod.MethodID,
			Chain:    in.PaymentMethod.Chain,
			Token:    in.PaymentMethod.Token,
			Network:  in.PaymentMethod.Network,
		}
	} else {
		methods := make([]wirePaymentMethod, 0, len(in.PaymentMethods))
		for _, m := range in.PaymentMethods {
			methods = append(methods, wirePaymentMethod{MethodID: m.MethodID, Chain: m.Chain, Token: m.Token, Network: m.Network})
		}
		body.PaymentMethods = methods
	}

	idempotencyEditor := func(_ context.Context, req *http.Request) error {
		if in.IdempotencyKey != "" {
			req.Header.Set("Idempotency-Key", in.IdempotencyKey)
		}
		return nil
	}
	resp, respBody, err := c.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().CreatePaymentSessionWithBody(ctx, "application/json", jsonReader(body), idempotencyEditor)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out wirePaymentSession
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return out.toAPIClient(), meta, nil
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
	var out wirePaymentSession
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return out.toAPIClient(), meta, nil
}

// wirePaymentSession mirrors the real PaymentSession schema. It is decoded
// directly rather than through plaidly-go's generated PaymentSession type
// so that a candidate-set response (no paymentMethod materialized yet) and
// the newer response fields (payment_url, explorer_url, qr_data, simulated)
// all decode correctly regardless of plaidly-go's own staleness.
type wirePaymentSession struct {
	SessionID      string            `json:"session_id"`
	MerchantID     string            `json:"merchant_id"`
	Address        string            `json:"address"`
	Status         string            `json:"status"`
	ExpectedAmount float64           `json:"expected_amount"`
	Currency       string            `json:"currency"`
	PaymentMethod  wirePaymentMethod `json:"paymentMethod"`
	PaymentURL     string            `json:"payment_url"`
	ExplorerURL    string            `json:"explorer_url"`
	QRData         string            `json:"qr_data"`
	Metadata       map[string]any    `json:"metadata"`
	CreatedAt      string            `json:"created_at"`
	ExpiresAt      string            `json:"expires_at"`
	CompletedAt    string            `json:"completed_at"`
	Demo           bool              `json:"demo"`
	Simulated      bool              `json:"simulated"`
}

func (in wirePaymentSession) toAPIClient() *apiclient.Checkout {
	return &apiclient.Checkout{
		ID:             in.SessionID,
		MerchantID:     in.MerchantID,
		Address:        in.Address,
		Status:         in.Status,
		ExpectedAmount: in.ExpectedAmount,
		Currency:       in.Currency,
		PaymentMethod: apiclient.CheckoutMethod{
			MethodID: in.PaymentMethod.MethodID,
			Chain:    in.PaymentMethod.Chain,
			Token:    in.PaymentMethod.Token,
			Network:  in.PaymentMethod.Network,
		},
		PaymentURL:  in.PaymentURL,
		ExplorerURL: in.ExplorerURL,
		QRData:      in.QRData,
		Metadata:    in.Metadata,
		CreatedAt:   in.CreatedAt,
		ExpiresAt:   in.ExpiresAt,
		CompletedAt: in.CompletedAt,
		Demo:        in.Demo,
		Simulated:   in.Simulated,
	}
}

// CheckoutSelectBackend implements CheckoutSelecter against the real,
// public (no-auth) POST /v1/payment_sessions/{session_id}/select_method.
// It is wired through RESTClient, not plaidly-go, because plaidly-go has no
// typed method for this endpoint and its checkout_intent.go file targets a
// different, nonexistent /v1/checkout_intents/* path — see DEPENDENCIES.md.
type CheckoutSelectBackend struct {
	rc RESTClient
}

func NewCheckoutSelectBackend(rc RESTClient) CheckoutSelectBackend {
	return CheckoutSelectBackend{rc: rc}
}

type selectPaymentMethodBody struct {
	PaymentMethod wirePaymentMethod `json:"paymentMethod"`
}

func (b CheckoutSelectBackend) Select(ctx context.Context, in apiclient.SelectCheckoutInput) (*apiclient.Checkout, apiclient.Meta, error) {
	body := selectPaymentMethodBody{PaymentMethod: wirePaymentMethod{
		MethodID: in.PaymentMethod.MethodID,
		Chain:    in.PaymentMethod.Chain,
		Token:    in.PaymentMethod.Token,
		Network:  in.PaymentMethod.Network,
	}}
	out, meta, err := decodeInto[wirePaymentSession](ctx, b.rc, in.IdempotencyKey != "", http.MethodPost, "/v1/payment_sessions/"+in.CheckoutID+"/select_method", body, in.IdempotencyKey)
	if err != nil {
		return nil, meta, err
	}
	return out.toAPIClient(), meta, nil
}
