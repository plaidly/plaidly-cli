package sdkbackend

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	plaidly "github.com/plaidly/plaidly-go"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func newTestClient(t *testing.T, srv *httptest.Server) *plaidly.Client {
	t.Helper()
	c, err := plaidly.NewClient("test-key", plaidly.WithBaseURL(srv.URL), plaidly.WithHTTPClient(&http.Client{}))
	if err != nil {
		t.Fatalf("plaidly.NewClient: %v", err)
	}
	return c
}

func TestRegistrationClient_RequestEmail_Success(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/merchants/email-verification", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"registration_intent_id":"intent_123","expires_at":"2026-01-01T00:15:00Z"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	rc := NewRegistrationClient(newTestClient(t, srv), Doer{Retries: 0})
	out, _, err := rc.RequestEmail(context.Background(), apiclient.RequestEmailVerificationInput{Email: "a@example.com"})
	if err != nil {
		t.Fatalf("RequestEmail: %v", err)
	}
	if out.RegistrationIntentID != "intent_123" {
		t.Errorf("RegistrationIntentID = %q, want intent_123", out.RegistrationIntentID)
	}
	if out.ExpiresAt == "" {
		t.Errorf("ExpiresAt is empty")
	}
}

func TestRegistrationClient_RequestEmail_ValidationError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/merchants/email-verification", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"code":"validation_error","message":"email is not valid"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	rc := NewRegistrationClient(newTestClient(t, srv), Doer{Retries: 0})
	_, _, err := rc.RequestEmail(context.Background(), apiclient.RequestEmailVerificationInput{Email: "bad"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRegistrationClient_ConfirmEmail_Success(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/merchants/email-verification/confirm", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"registration_intent_id":"intent_123","verified":true}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	rc := NewRegistrationClient(newTestClient(t, srv), Doer{Retries: 0})
	out, _, err := rc.ConfirmEmail(context.Background(), apiclient.ConfirmEmailVerificationInput{RegistrationIntentID: "intent_123", Code: "123456"})
	if err != nil {
		t.Fatalf("ConfirmEmail: %v", err)
	}
	if !out.Verified {
		t.Errorf("Verified = false, want true")
	}
}
