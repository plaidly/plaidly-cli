package sdkbackend

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func TestCredentialsBackend_Rotate_APIKey(t *testing.T) {
	var lastBody map[string]any
	var lastIdempotencyKey string
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/credentials/rotate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		lastIdempotencyKey = r.Header.Get("Idempotency-Key")
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastBody)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"id":"merchant_1","name":"Acme","created_at":"2026-01-01T00:00:00Z","api_key":"sk_live_freshvalue"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewCredentialsBackend(newTestClient(t, srv), Doer{Retries: 0})
	rc, _, err := backend.Rotate(context.Background(), apiclient.RotateCredentialInput{Type: "api_key", IdempotencyKey: "idem-1"})
	if err != nil {
		t.Fatalf("Rotate: %v", err)
	}
	if rc.Secret != "sk_live_freshvalue" {
		t.Errorf("Secret = %q, want sk_live_freshvalue", rc.Secret)
	}
	if rc.Type != "api_key" {
		t.Errorf("Type = %q, want api_key", rc.Type)
	}
	if lastIdempotencyKey != "idem-1" {
		t.Errorf("Idempotency-Key header = %q, want idem-1", lastIdempotencyKey)
	}
	if lastBody["credential_type"] != "api_key" {
		t.Errorf("request credential_type = %v, want api_key", lastBody["credential_type"])
	}
}

func TestCredentialsBackend_Rotate_WebhookSecret(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/credentials/rotate", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"id":"merchant_1","name":"Acme","created_at":"2026-01-01T00:00:00Z","webhook_secret":"whsec_freshvalue"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewCredentialsBackend(newTestClient(t, srv), Doer{Retries: 0})
	rc, _, err := backend.Rotate(context.Background(), apiclient.RotateCredentialInput{Type: "webhook_secret"})
	if err != nil {
		t.Fatalf("Rotate: %v", err)
	}
	if rc.Secret != "whsec_freshvalue" {
		t.Errorf("Secret = %q, want whsec_freshvalue", rc.Secret)
	}
}

func TestCredentialsBackend_Rotate_InvalidType(t *testing.T) {
	backend := NewCredentialsBackend(newTestClient(t, httptest.NewServer(http.NewServeMux())), Doer{Retries: 0})
	_, _, err := backend.Rotate(context.Background(), apiclient.RotateCredentialInput{Type: "not-a-real-type"})
	if err == nil {
		t.Fatal("expected a validation error for an invalid credential type")
	}
}

func TestCredentialsBackend_Revoke_RefetchesStatus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/credentials/revoke", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"id":"merchant_1","name":"Acme","created_at":"2026-01-01T00:00:00Z"}`))
	})
	mux.HandleFunc("/v1/me/credentials", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"api_key_prefix":"sk_...ab12","sandbox":true,"webhook_secret_configured":false,"created_at":"2026-01-01T00:00:00Z"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewCredentialsBackend(newTestClient(t, srv), Doer{Retries: 0})
	cred, _, err := backend.Revoke(context.Background(), apiclient.RevokeCredentialInput{Type: "api_key"})
	if err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if cred.Type != "api_key" || cred.Masked != "sk_...ab12" {
		t.Errorf("cred = %+v, want masked api_key status", cred)
	}
}

func TestCredentialsBackend_List_BothSlots(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/credentials", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{
			"api_key_prefix": "sk_...ab12",
			"api_key_created_at": "2026-01-01T00:00:00Z",
			"api_key_last_rotated_at": "2026-02-01T00:00:00Z",
			"sandbox": true,
			"webhook_secret_configured": true,
			"webhook_secret_mask": "whsec_...cd34",
			"previous_webhook_secret_expires_at": "2026-03-01T00:00:00Z",
			"created_at": "2026-01-01T00:00:00Z"
		}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewCredentialsBackend(newTestClient(t, srv), Doer{Retries: 0})
	list, _, err := backend.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("List returned %d entries, want 2", len(list))
	}
	if list[0].Type != "api_key" || list[0].Masked != "sk_...ab12" || list[0].LastRotatedAt != "2026-02-01T00:00:00Z" {
		t.Errorf("api_key entry = %+v", list[0])
	}
	if list[1].Type != "webhook_secret" || !list[1].Configured || list[1].Masked != "whsec_...cd34" || list[1].PreviousExpiresAt != "2026-03-01T00:00:00Z" {
		t.Errorf("webhook_secret entry = %+v", list[1])
	}
}

func TestCredentialsBackend_NeverLeaksFullSecretInStatus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me/credentials", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"api_key_prefix":"sk_...ab12","sandbox":true,"webhook_secret_configured":true,"webhook_secret_mask":"whsec_...cd34","created_at":"2026-01-01T00:00:00Z"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewCredentialsBackend(newTestClient(t, srv), Doer{Retries: 0})
	list, _, err := backend.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	raw, err := json.Marshal(list)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), `"secret"`) {
		t.Errorf("credentials list output must never contain a raw secret field: %s", raw)
	}
}
