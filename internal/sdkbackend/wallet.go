package sdkbackend

import (
	"context"
	"encoding/json"
	"net/http"

	plaidly "github.com/plaidly/plaidly-go"
	"github.com/plaidly/plaidly-go/generated/plaidlyapi"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

type WalletBackend struct {
	client *plaidly.Client
	doer   Doer
}

func NewWalletBackend(client *plaidly.Client, doer Doer) WalletBackend {
	return WalletBackend{client: client, doer: doer}
}

func (w WalletBackend) List(ctx context.Context) ([]apiclient.Wallet, apiclient.Meta, error) {
	resp, body, err := w.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return w.client.Raw().ListWallets(ctx)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, body)
	}
	var out []plaidlyapi.Wallet
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	wallets := make([]apiclient.Wallet, 0, len(out))
	for _, wl := range out {
		wallets = append(wallets, convertWallet(&wl))
	}
	return wallets, meta, nil
}

func (w WalletBackend) Get(ctx context.Context, id string) (*apiclient.Wallet, apiclient.Meta, error) {
	resp, body, err := w.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return w.client.Raw().GetWallet(ctx, id)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, body)
	}
	var out plaidlyapi.Wallet
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	converted := convertWallet(&out)
	return &converted, meta, nil
}

func convertWallet(in *plaidlyapi.Wallet) apiclient.Wallet {
	out := apiclient.Wallet{
		ID:        in.Id,
		Address:   in.Address,
		Network:   in.Network,
		Type:      in.Type,
		CreatedAt: in.CreatedAt,
	}
	if in.AssignedSessionId != nil {
		out.AssignedSessionID = *in.AssignedSessionId
	}
	return out
}
