package sdkbackend

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func TestPaymentMethodPolicyUpdater_Success(t *testing.T) {
	var lastBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/payment_method_policy", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("method = %s, want PUT", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastBody)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{
			"environment": "sandbox",
			"version": 2,
			"updated_at": "2026-01-01T00:00:00Z",
			"entries": [
				{"chain":"solana","network":"mainnet","token":"USDC","kind":"spl","enabled":true,"eligible":true,"effective":true},
				{"chain":"ethereum","network":"mainnet","token":"USDC","kind":"erc20","enabled":false,"eligible":true,"effective":false}
			]
		}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	updater := NewPaymentMethodPolicyUpdater(newTestClient(t, srv), Doer{Retries: 0})
	policy, _, err := updater.PolicyUpdate(context.Background(), apiclient.UpdatePaymentMethodPolicyInput{
		Enabled: []apiclient.Asset{{Chain: "solana", Network: "mainnet", Token: "USDC"}},
	})
	if err != nil {
		t.Fatalf("PolicyUpdate: %v", err)
	}
	if len(policy.Enabled) != 1 || policy.Enabled[0].Chain != "solana" {
		t.Errorf("Enabled = %+v, want one solana entry", policy.Enabled)
	}
	if len(policy.Disabled) != 1 || policy.Disabled[0].Chain != "ethereum" {
		t.Errorf("Disabled = %+v, want one ethereum entry", policy.Disabled)
	}

	enabled, _ := lastBody["enabled"].([]any)
	if len(enabled) != 1 {
		t.Fatalf("request body enabled = %v, want one entry", enabled)
	}
}

func TestPaymentMethodPolicyUpdater_ValidationError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/payment_method_policy", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"code":"validation_error","message":"unsupported identity"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	updater := NewPaymentMethodPolicyUpdater(newTestClient(t, srv), Doer{Retries: 0})
	_, _, err := updater.PolicyUpdate(context.Background(), apiclient.UpdatePaymentMethodPolicyInput{
		Enabled: []apiclient.Asset{{Chain: "bogus", Network: "mainnet", Token: "USDC"}},
	})
	if err == nil {
		t.Fatal("expected an error")
	}
}
