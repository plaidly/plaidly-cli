package sdkbackend

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func leadingZeroBitsForTest(sum []byte) int {
	count := 0
	for _, b := range sum {
		if b == 0 {
			count += 8
			continue
		}
		for mask := byte(0x80); mask > 0; mask >>= 1 {
			if b&mask != 0 {
				return count
			}
			count++
		}
	}
	return count
}

func TestMerchantRegisterer_Register_PoWRequired(t *testing.T) {
	const challenge = "test-challenge-value"
	const difficulty = 8

	var lastRegisterBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/merchants/registration-proof-of-work", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"required":true,"algorithm_version":"sha256-leading-zero-bits-v1","challenge":"` + challenge + `","challenge_id":"chal_1","difficulty":` + strconv.Itoa(difficulty) + `,"expires_at":"2026-01-01T00:15:00Z"}`))
	})
	mux.HandleFunc("/v1/merchants", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastRegisterBody)
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"id":"merchant_new","name":"Acme","created_at":"2026-01-01T00:00:00Z","api_key":"sk_sandbox_abc","webhook_secret":"whsec_abc","sandbox":true}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	registerer := NewMerchantRegisterer(newTestClient(t, srv), Doer{Retries: 0})
	m, _, err := registerer.Register(context.Background(), apiclient.RegisterMerchantInput{
		Name:                 "Acme",
		Environment:          "sandbox",
		RegistrationIntentID: "intent_123",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if m.ID != "merchant_new" {
		t.Errorf("ID = %q, want merchant_new", m.ID)
	}
	if m.APIKey != "sk_sandbox_abc" {
		t.Errorf("APIKey = %q, want sk_sandbox_abc", m.APIKey)
	}
	if m.Environment != "sandbox" {
		t.Errorf("Environment = %q, want sandbox", m.Environment)
	}

	nonce, _ := lastRegisterBody["proof_of_work_nonce"].(string)
	if nonce == "" {
		t.Fatal("expected a solved proof_of_work_nonce to be sent")
	}
	sum := sha256.Sum256([]byte(challenge + ":" + nonce))
	if got := leadingZeroBitsForTest(sum[:]); got < difficulty {
		t.Errorf("solved nonce only satisfies %d leading zero bits, want >= %d", got, difficulty)
	}
	if challengeID, _ := lastRegisterBody["proof_of_work_challenge_id"].(string); challengeID != "chal_1" {
		t.Errorf("proof_of_work_challenge_id = %q, want chal_1", challengeID)
	}
	if intentID, _ := lastRegisterBody["registration_intent_id"].(string); intentID != "intent_123" {
		t.Errorf("registration_intent_id = %q, want intent_123", intentID)
	}
}

func TestMerchantRegisterer_Register_InvitationBypassesPoW(t *testing.T) {
	var lastRegisterBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/merchants/registration-proof-of-work", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"required":false}`))
	})
	mux.HandleFunc("/v1/merchants", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastRegisterBody)
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"id":"merchant_new","name":"Acme","created_at":"2026-01-01T00:00:00Z","api_key":"sk_sandbox_abc","sandbox":true}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	registerer := NewMerchantRegisterer(newTestClient(t, srv), Doer{Retries: 0})
	_, _, err := registerer.Register(context.Background(), apiclient.RegisterMerchantInput{
		Name:                 "Acme",
		Environment:          "sandbox",
		RegistrationIntentID: "intent_via_invite",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if _, ok := lastRegisterBody["proof_of_work_nonce"]; ok {
		t.Errorf("expected no proof_of_work_nonce in request when PoW is not required, got %v", lastRegisterBody["proof_of_work_nonce"])
	}
}

func TestMerchantRegisterer_Register_MissingIntentID(t *testing.T) {
	registerer := NewMerchantRegisterer(newTestClient(t, httptest.NewServer(http.NewServeMux())), Doer{Retries: 0})
	_, _, err := registerer.Register(context.Background(), apiclient.RegisterMerchantInput{Name: "Acme"})
	if err == nil {
		t.Fatal("expected an error when registration_intent_id is missing")
	}
}

func TestMerchantGetter_ConvertsSandboxToEnvironment(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"id":"merchant_1","name":"Acme","created_at":"2026-01-01T00:00:00Z","sandbox":false}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	getter := NewMerchantGetter(newTestClient(t, srv), Doer{Retries: 0})
	m, _, err := getter.Get(context.Background())
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if m.Environment != "production" {
		t.Errorf("Environment = %q, want production", m.Environment)
	}
	if m.APIKey != "" {
		t.Errorf("APIKey should never be populated on Get, got %q", m.APIKey)
	}
}
