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

type PaymentMethodPolicyUpdater struct {
	client *plaidly.Client
	doer   Doer
}

func NewPaymentMethodPolicyUpdater(client *plaidly.Client, doer Doer) PaymentMethodPolicyUpdater {
	return PaymentMethodPolicyUpdater{client: client, doer: doer}
}

func (p PaymentMethodPolicyUpdater) PolicyUpdate(ctx context.Context, in apiclient.UpdatePaymentMethodPolicyInput) (*apiclient.PaymentMethodPolicy, apiclient.Meta, error) {
	identities := make([]plaidlyapi.PaymentMethodPolicyIdentity, 0, len(in.Enabled))
	for _, a := range in.Enabled {
		identities = append(identities, plaidlyapi.PaymentMethodPolicyIdentity{
			Chain:   a.Chain,
			Network: a.Network,
			Token:   a.Token,
		})
	}
	body := plaidlyapi.UpdatePaymentMethodPolicyRequest{Enabled: identities}
	resp, respBody, err := p.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return p.client.Raw().UpdatePaymentMethodPolicy(ctx, body)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.PaymentMethodPolicyState
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return convertPaymentMethodPolicyState(&out), meta, nil
}

func convertPaymentMethodPolicyState(in *plaidlyapi.PaymentMethodPolicyState) *apiclient.PaymentMethodPolicy {
	out := &apiclient.PaymentMethodPolicy{}
	for _, e := range in.Entries {
		asset := apiclient.Asset{Chain: e.Chain, Token: e.Token, Network: e.Network}
		if e.Enabled {
			out.Enabled = append(out.Enabled, asset)
		} else {
			out.Disabled = append(out.Disabled, asset)
		}
	}
	if in.UpdatedAt != nil {
		out.UpdatedAt = in.UpdatedAt.Format(time.RFC3339)
	}
	return out
}
