package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"

	plaidly "github.com/plaidly/plaidly-go"
	"github.com/plaidly/plaidly-go/generated/plaidlyapi"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

type PaymentMethodLister struct {
	client *plaidly.Client
	doer   Doer
}

func NewPaymentMethodLister(client *plaidly.Client, doer Doer) PaymentMethodLister {
	return PaymentMethodLister{client: client, doer: doer}
}

func (p PaymentMethodLister) List(ctx context.Context) ([]apiclient.PaymentMethod, apiclient.Meta, error) {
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
