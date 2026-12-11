package cli

import (
	"encoding/json"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

func parseJSONMap(s string) (map[string]any, error) {
	if s == "" {
		return nil, nil
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, apierror.Usage("invalid JSON: " + err.Error())
	}
	return out, nil
}

func parseAssets(chains, tokens, networks []string) []apiclient.Asset {
	n := len(chains)
	if len(tokens) < n {
		n = len(tokens)
	}
	if len(networks) < n {
		n = len(networks)
	}
	assets := make([]apiclient.Asset, 0, n)
	for i := 0; i < n; i++ {
		assets = append(assets, apiclient.Asset{Chain: chains[i], Token: tokens[i], Network: networks[i]})
	}
	return assets
}
