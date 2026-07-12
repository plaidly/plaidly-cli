package sdkbackend

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func TestCheckoutSelecter_Success(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/payment_sessions/sess_1/select_method", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{
			"session_id":"sess_1","merchant_id":"merchant_1","address":"0xDEADBEEF","status":"pending",
			"expected_amount":10.5,"received_amount":0,"created_at":"2026-01-01T00:00:00Z",
			"expires_at":"2026-01-01T00:15:00Z","updated_at":"2026-01-01T00:00:00Z","demo":false,"metadata":{},
			"paymentMethod":{"chain":"ethereum","token":"USDC","network":"mainnet","methodID":0}
		}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	selecter := NewCheckoutSelecter(newTestClient(t, srv), Doer{Retries: 0})
	checkout, _, err := selecter.Select(context.Background(), apiclient.SelectCheckoutInput{
		CheckoutID:    "sess_1",
		PaymentMethod: apiclient.Asset{Chain: "ethereum", Token: "USDC", Network: "mainnet"},
	})
	if err != nil {
		t.Fatalf("Select: %v", err)
	}
	if checkout.ID != "sess_1" {
		t.Errorf("ID = %q, want sess_1", checkout.ID)
	}
	if checkout.PaymentMethod.Chain != "ethereum" {
		t.Errorf("PaymentMethod.Chain = %q, want ethereum", checkout.PaymentMethod.Chain)
	}
}

func TestCheckoutSelecter_NotFound(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/payment_sessions/sess_missing/select_method", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"code":"not_found","message":"payment session not found"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	selecter := NewCheckoutSelecter(newTestClient(t, srv), Doer{Retries: 0})
	_, _, err := selecter.Select(context.Background(), apiclient.SelectCheckoutInput{
		CheckoutID:    "sess_missing",
		PaymentMethod: apiclient.Asset{Chain: "ethereum", Token: "USDC", Network: "mainnet"},
	})
	if err == nil {
		t.Fatal("expected an error")
	}
}
