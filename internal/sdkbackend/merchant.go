package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"

	plaidly "github.com/plaidly/plaidly-go"
	"github.com/plaidly/plaidly-go/generated/plaidlyapi"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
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
	return out
}
