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

func TestWebhookBackend_Configure_Success(t *testing.T) {
	var lastBody map[string]any
	var lastIdempotencyKey string
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("method = %s, want PUT", r.Method)
		}
		lastIdempotencyKey = r.Header.Get("Idempotency-Key")
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastBody)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"id":"merchant_1","name":"Acme","created_at":"2026-01-01T00:00:00Z","webhook_url":"https://example.com/hook"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewWebhookBackend(newTestClient(t, srv), Doer{Retries: 0})
	cfg, _, err := backend.Configure(context.Background(), apiclient.ConfigureWebhookInput{URL: "https://example.com/hook", IdempotencyKey: "idem-1"})
	if err != nil {
		t.Fatalf("Configure: %v", err)
	}
	if cfg.URL != "https://example.com/hook" || cfg.MerchantID != "merchant_1" || cfg.Status != "configured" {
		t.Errorf("cfg = %+v", cfg)
	}
	if cfg.UpdatedAt == "" {
		t.Error("UpdatedAt should be stamped even though the wire Merchant shape has no updated_at field")
	}
	if lastIdempotencyKey != "idem-1" {
		t.Errorf("Idempotency-Key header = %q, want idem-1", lastIdempotencyKey)
	}
	if lastBody["webhook_url"] != "https://example.com/hook" {
		t.Errorf("request webhook_url = %v", lastBody["webhook_url"])
	}
}

func TestWebhookBackend_Configure_SSRFRejected(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/webhook", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"code":"validation_error","message":"webhook_url resolves to a blocked private range"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewWebhookBackend(newTestClient(t, srv), Doer{Retries: 0})
	_, _, err := backend.Configure(context.Background(), apiclient.ConfigureWebhookInput{URL: "http://169.254.169.254/latest/meta-data"})
	if err == nil {
		t.Fatal("expected an error for an SSRF-blocked webhook URL")
	}
}

func TestWebhookBackend_Test_Delivered(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/webhook/test", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"delivered":true,"status_code":200,"message":"ok"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewWebhookBackend(newTestClient(t, srv), Doer{Retries: 0})
	result, _, err := backend.Test(context.Background(), apiclient.TestWebhookInput{})
	if err != nil {
		t.Fatalf("Test: %v", err)
	}
	if !result.Delivered || result.StatusCode != 200 {
		t.Errorf("result = %+v", result)
	}
	if result.AttemptedAt == "" {
		t.Error("AttemptedAt should be stamped even though the wire result has no timestamp field")
	}
}

func TestWebhookBackend_Test_DeliveryFailed(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/webhook/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"delivered":false,"status_code":500,"message":"endpoint returned 500"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewWebhookBackend(newTestClient(t, srv), Doer{Retries: 0})
	result, _, err := backend.Test(context.Background(), apiclient.TestWebhookInput{})
	if err != nil {
		t.Fatalf("Test: %v", err)
	}
	if result.Delivered {
		t.Error("Delivered = true, want false")
	}
	if result.Message != "endpoint returned 500" {
		t.Errorf("Message = %q", result.Message)
	}
}
