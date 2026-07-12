package cli

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var updateGolden = flag.Bool("update", false, "update golden files")

var (
	uuidRe = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	tsRe   = regexp.MustCompile(`\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})`)
)

func normalize(s string) string {
	s = uuidRe.ReplaceAllString(s, "<UUID>")
	s = tsRe.ReplaceAllString(s, "<TIMESTAMP>")
	return s
}

func runCLI(t *testing.T, args []string, stdin string) (stdout, stderr string, exitCode int) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	exitCode = Run(args, strings.NewReader(stdin), &outBuf, &errBuf)
	return outBuf.String(), errBuf.String(), exitCode
}

func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "golden", name)
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden file %s: %v (run go test -run %s -update to create it)", path, err, t.Name())
	}
	gotN := normalize(got)
	wantN := normalize(string(want))
	if gotN != wantN {
		t.Errorf("golden mismatch for %s\n--- got (normalized) ---\n%s\n--- want (normalized) ---\n%s", name, gotN, wantN)
	}
}

func assertExitCode(t *testing.T, want, got int) {
	t.Helper()
	if want != got {
		t.Errorf("exit code = %d, want %d", got, want)
	}
}

type fakeAPI struct {
	srv *httptest.Server

	getMeStatus int
	getMeBody   string

	createSessionStatus int
	createSessionBody   string
	lastIdempotencyKey  string

	getSessionStatus int
	getSessionBody   string

	selectMethodStatus int
	selectMethodBody   string

	policyUpdateStatus int
	policyUpdateBody   string

	requestEmailStatus int
	requestEmailBody   string

	confirmEmailStatus int
	confirmEmailBody   string

	powStatus int
	powBody   string

	registerStatus int
	registerBody   string

	credStatusStatus int
	credStatusBody   string

	rotateStatus int
	rotateBody   string

	revokeStatus int
	revokeBody   string

	webhookUpdateStatus int
	webhookUpdateBody   string

	webhookTestStatus int
	webhookTestBody   string

	lastWebhookIdempotencyKey string
}

func newFakeAPI() *fakeAPI {
	f := &fakeAPI{
		getMeStatus:         200,
		createSessionStatus: 201,
		getSessionStatus:    200,
		selectMethodStatus:  200,
		policyUpdateStatus:  200,
		requestEmailStatus:  200,
		confirmEmailStatus:  200,
		powStatus:           200,
		registerStatus:      201,
		credStatusStatus:    200,
		rotateStatus:        200,
		revokeStatus:        200,
		webhookUpdateStatus: 200,
		webhookTestStatus:   200,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/me", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "srv-req-me-1")
		w.WriteHeader(f.getMeStatus)
		_, _ = w.Write([]byte(f.getMeBody))
	})
	mux.HandleFunc("/v1/me/payment_method_policy", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "srv-req-policy-1")
		w.WriteHeader(f.policyUpdateStatus)
		_, _ = w.Write([]byte(f.policyUpdateBody))
	})
	mux.HandleFunc("/v1/payment_sessions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			f.lastIdempotencyKey = r.Header.Get("Idempotency-Key")
			w.Header().Set("X-Request-Id", "srv-req-create-1")
			w.WriteHeader(f.createSessionStatus)
			_, _ = w.Write([]byte(f.createSessionBody))
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
	mux.HandleFunc("/v1/payment_sessions/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/select_method") {
			w.Header().Set("X-Request-Id", "srv-req-select-1")
			w.WriteHeader(f.selectMethodStatus)
			_, _ = w.Write([]byte(f.selectMethodBody))
			return
		}
		w.Header().Set("X-Request-Id", "srv-req-get-1")
		w.WriteHeader(f.getSessionStatus)
		_, _ = w.Write([]byte(f.getSessionBody))
	})
	mux.HandleFunc("/v1/merchants/email-verification", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "srv-req-req-email-1")
		w.WriteHeader(f.requestEmailStatus)
		_, _ = w.Write([]byte(f.requestEmailBody))
	})
	mux.HandleFunc("/v1/merchants/email-verification/confirm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "srv-req-confirm-email-1")
		w.WriteHeader(f.confirmEmailStatus)
		_, _ = w.Write([]byte(f.confirmEmailBody))
	})
	mux.HandleFunc("/v1/merchants/registration-proof-of-work", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "srv-req-pow-1")
		w.WriteHeader(f.powStatus)
		_, _ = w.Write([]byte(f.powBody))
	})
	mux.HandleFunc("/v1/merchants", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "srv-req-register-1")
		w.WriteHeader(f.registerStatus)
		_, _ = w.Write([]byte(f.registerBody))
	})
	mux.HandleFunc("/v1/me/credentials", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "srv-req-cred-status-1")
		w.WriteHeader(f.credStatusStatus)
		_, _ = w.Write([]byte(f.credStatusBody))
	})
	mux.HandleFunc("/v1/me/credentials/rotate", func(w http.ResponseWriter, r *http.Request) {
		f.lastIdempotencyKey = r.Header.Get("Idempotency-Key")
		w.Header().Set("X-Request-Id", "srv-req-cred-rotate-1")
		w.WriteHeader(f.rotateStatus)
		_, _ = w.Write([]byte(f.rotateBody))
	})
	mux.HandleFunc("/v1/me/credentials/revoke", func(w http.ResponseWriter, r *http.Request) {
		f.lastIdempotencyKey = r.Header.Get("Idempotency-Key")
		w.Header().Set("X-Request-Id", "srv-req-cred-revoke-1")
		w.WriteHeader(f.revokeStatus)
		_, _ = w.Write([]byte(f.revokeBody))
	})
	mux.HandleFunc("/v1/me/webhook", func(w http.ResponseWriter, r *http.Request) {
		f.lastWebhookIdempotencyKey = r.Header.Get("Idempotency-Key")
		w.Header().Set("X-Request-Id", "srv-req-webhook-update-1")
		w.WriteHeader(f.webhookUpdateStatus)
		_, _ = w.Write([]byte(f.webhookUpdateBody))
	})
	mux.HandleFunc("/v1/me/webhook/test", func(w http.ResponseWriter, r *http.Request) {
		f.lastWebhookIdempotencyKey = r.Header.Get("Idempotency-Key")
		w.Header().Set("X-Request-Id", "srv-req-webhook-test-1")
		w.WriteHeader(f.webhookTestStatus)
		_, _ = w.Write([]byte(f.webhookTestBody))
	})
	f.srv = httptest.NewServer(mux)
	return f
}

func (f *fakeAPI) Close() { f.srv.Close() }

func baseArgs(f *fakeAPI, apiKey string) []string {
	args := []string{"--base-url", f.srv.URL}
	if apiKey != "" {
		args = append(args, "--api-key-file", writeTempKeyFile(apiKey))
	}
	return args
}

func writeTempKeyFile(key string) string {
	f, err := os.CreateTemp("", "plaidly-cli-test-key-*")
	if err != nil {
		panic(err)
	}
	if _, err := f.WriteString(key); err != nil {
		panic(err)
	}
	_ = f.Close()
	if err := os.Chmod(f.Name(), 0o600); err != nil {
		panic(err)
	}
	return f.Name()
}

func TestMerchantGetReal_Success(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.getMeBody = `{"id":"merchant_123","name":"Acme Sandbox","email":"acme@example.com","created_at":"2026-01-01T00:00:00Z","api_key":"sk_should_not_appear"}`

	args := append(baseArgs(f, "test-key"), "merchant", "get")
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	if strings.Contains(stdout, "sk_should_not_appear") {
		t.Errorf("merchant get output must not leak api_key from the current GetMe wire shape:\n%s", stdout)
	}
	assertGolden(t, "merchant_get_success.json", stdout)
}

func TestMerchantGetReal_AuthError(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.getMeStatus = 401
	f.getMeBody = `{"code":"unauthorized","message":"invalid API key"}`

	args := append(baseArgs(f, "bad-key"), "merchant", "get")
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 3, code)
	assertGolden(t, "merchant_get_auth_error.json", stdout)
}

func TestCheckoutCreateReal_Success(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.createSessionBody = `{"session_id":"sess_abc123","merchant_id":"merchant_123","address":"0xDEADBEEF","status":"pending","expected_amount":10.5,"received_amount":0,"created_at":"2026-01-01T00:00:00Z","expires_at":"2026-01-01T00:15:00Z","updated_at":"2026-01-01T00:00:00Z","demo":false,"metadata":{},"paymentMethod":{"chain":"ethereum","token":"USDC","network":"mainnet","methodID":0}}`

	args := append(baseArgs(f, "test-key"),
		"checkout", "create",
		"--amount", "10.5",
		"--chain", "ethereum",
		"--token", "USDC",
		"--network", "mainnet",
		"--idempotency-key", "fixed-idem-key-1",
	)
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	if f.lastIdempotencyKey != "fixed-idem-key-1" {
		t.Errorf("Idempotency-Key header = %q, want %q", f.lastIdempotencyKey, "fixed-idem-key-1")
	}
	assertGolden(t, "checkout_create_success.json", stdout)
}

func TestCheckoutCreateReal_ValidationError(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.createSessionStatus = 422
	f.createSessionBody = `{"code":"validation_error","message":"amount must be positive"}`

	args := append(baseArgs(f, "test-key"),
		"checkout", "create",
		"--amount", "10.5",
		"--chain", "ethereum",
		"--token", "USDC",
		"--network", "mainnet",
	)
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 7, code)
	assertGoldenErrorShape(t, "checkout_create_validation_error.json", stdout, "VALIDATION_ERROR", 422)
}

func TestCheckoutGetReal_NotFound(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.getSessionStatus = 404
	f.getSessionBody = `{"code":"not_found","message":"payment session not found"}`

	args := append(baseArgs(f, "test-key"), "checkout", "get", "sess_missing")
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 4, code)
	assertGoldenErrorShape(t, "checkout_get_not_found.json", stdout, "NOT_FOUND", 404)
}

func assertGoldenErrorShape(t *testing.T, name, got, wantCode string, wantStatus int) {
	t.Helper()
	assertGolden(t, name, got)
	var env struct {
		Error struct {
			Code       string `json:"code"`
			HTTPStatus int    `json:"http_status"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(got), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, got)
	}
	if env.Error.Code != wantCode {
		t.Errorf("error.code = %q, want %q", env.Error.Code, wantCode)
	}
	if env.Error.HTTPStatus != wantStatus {
		t.Errorf("error.http_status = %d, want %d", env.Error.HTTPStatus, wantStatus)
	}
}

func TestStoreMockRoundTrip(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"store", "create", "--name", "vps-shop-2", "--idempotency-key", "store-create-key-1"}, "")
	assertExitCode(t, 0, code)
	assertGolden(t, "store_create_success.json", stdout)

	var env struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("parse create output: %v", err)
	}
	if env.Data.ID == "" {
		t.Fatal("expected a non-empty store id")
	}
}

func TestStoreMockGet(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"store", "get", "store_seed_0001"}, "")
	assertExitCode(t, 0, code)
	assertGolden(t, "store_get_seed.json", stdout)
}

func TestStoreMockList(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"store", "list"}, "")
	assertExitCode(t, 0, code)
	assertGolden(t, "store_list_seed.json", stdout)
}

func TestStoreMockNotFound(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"store", "get", "store_does_not_exist"}, "")
	assertExitCode(t, 4, code)
	assertGoldenErrorShape(t, "store_get_not_found.json", stdout, "NOT_FOUND", 404)
}

func TestUsageError_UnknownFlag(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"merchant", "register", "--does-not-exist"}, "")
	assertExitCode(t, 2, code)
	assertGoldenErrorShape(t, "usage_error_unknown_flag.json", stdout, "USAGE_ERROR", 0)
}

func TestConflictError_IdempotencyMismatch(t *testing.T) {
	stateFile := filepath.Join(t.TempDir(), "mock-state.json")
	_, _, code := runCLI(t, []string{"--mock-state-file", stateFile, "store", "create", "--name", "conflict-a", "--idempotency-key", "shared-key"}, "")
	assertExitCode(t, 0, code)
	stdout, _, code2 := runCLI(t, []string{"--mock-state-file", stateFile, "store", "create", "--name", "conflict-b", "--idempotency-key", "shared-key"}, "")
	assertExitCode(t, 5, code2)
	assertGoldenErrorShape(t, "store_create_conflict.json", stdout, "CONFLICT", 409)
}

func TestValidationError_CredentialsRotateBadType(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"credentials", "rotate", "--type", "not-a-real-type"}, "")
	assertExitCode(t, 7, code)
	assertGoldenErrorShape(t, "credentials_rotate_validation_error.json", stdout, "VALIDATION_ERROR", 422)
}

func TestCredentialsRotate_TTYRefusal(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.rotateBody = `{"id":"merchant_1","name":"Acme","created_at":"2026-01-01T00:00:00Z","api_key":"sk_should_not_appear_on_tty"}`

	t.Setenv("PLAIDLY_CLI_FORCE_TTY", "1")
	args := append(baseArgs(f, "test-key"), "credentials", "rotate", "--type", "api_key")
	stdout, stderr, code := runCLI(t, args, "")
	assertExitCode(t, 2, code)
	if !strings.Contains(stderr, "refusing to print") {
		t.Errorf("expected stderr warning about refusing to print a secret, got: %q", stderr)
	}
	assertGoldenErrorShape(t, "credentials_rotate_tty_refusal.json", stdout, "SECRET_REVEAL_REQUIRED", 0)
}

func TestCredentialsRotate_PipedSuccess(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.rotateBody = `{"id":"merchant_1","name":"Acme","created_at":"2026-01-01T00:00:00Z","api_key":"sk_fresh_value"}`

	args := append(baseArgs(f, "test-key"), "credentials", "rotate", "--type", "api_key", "--idempotency-key", "rotate-key-1")
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	if f.lastIdempotencyKey != "rotate-key-1" {
		t.Errorf("Idempotency-Key header = %q, want rotate-key-1", f.lastIdempotencyKey)
	}
	var env struct {
		Data struct {
			Secret string `json:"secret"`
			Type   string `json:"type"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("parse rotate output: %v", err)
	}
	if env.Data.Secret != "sk_fresh_value" {
		t.Fatalf("secret = %q, want sk_fresh_value", env.Data.Secret)
	}
	if env.Data.Type != "api_key" {
		t.Fatalf("type = %q, want api_key", env.Data.Type)
	}
}

func TestCredentialsRotate_NoAPIKeyIsAuthError(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"credentials", "rotate", "--type", "api_key"}, "")
	assertExitCode(t, 3, code)
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, stdout)
	}
	if env.Error.Code != "AUTH_ERROR" {
		t.Errorf("error.code = %q, want AUTH_ERROR", env.Error.Code)
	}
}

func TestCredentialsRevokeReal_Success(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.revokeBody = `{"id":"merchant_1","name":"Acme","created_at":"2026-01-01T00:00:00Z"}`
	f.credStatusBody = `{"api_key_prefix":"plaidly_sk_live_...a1b2","sandbox":true,"webhook_secret_configured":false,"created_at":"2026-01-01T00:00:00Z"}`

	args := append(baseArgs(f, "test-key"), "credentials", "revoke", "--type", "api_key", "--idempotency-key", "revoke-key-1")
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	if f.lastIdempotencyKey != "revoke-key-1" {
		t.Errorf("Idempotency-Key header = %q, want revoke-key-1", f.lastIdempotencyKey)
	}
	assertGolden(t, "credentials_revoke_success.json", stdout)
}

func TestCredentialsListReal_Success(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.credStatusBody = `{"api_key_prefix":"plaidly_sk_live_...a1b2","api_key_created_at":"2026-01-01T00:00:00Z","sandbox":true,"webhook_secret_configured":true,"webhook_secret_mask":"plaidly_whsec_...c3d4","webhook_secret_last_rotated_at":"2026-02-01T00:00:00Z","created_at":"2026-01-01T00:00:00Z"}`

	args := append(baseArgs(f, "test-key"), "credentials", "list")
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	if strings.Contains(stdout, "plaidly_sk_live_...a1b2") == false {
		t.Errorf("expected masked api key prefix in output: %s", stdout)
	}
	assertGolden(t, "credentials_list_success.json", stdout)
}

func TestWebhookConfigureReal_Success(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.webhookUpdateBody = `{"id":"merchant_1","name":"Acme","created_at":"2026-01-01T00:00:00Z","webhook_url":"https://example.com/hook"}`

	args := append(baseArgs(f, "test-key"), "webhook", "configure", "--url", "https://example.com/hook", "--idempotency-key", "webhook-configure-key-1")
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	if f.lastWebhookIdempotencyKey != "webhook-configure-key-1" {
		t.Errorf("Idempotency-Key header = %q, want webhook-configure-key-1", f.lastWebhookIdempotencyKey)
	}
	assertGolden(t, "webhook_configure_success.json", stdout)
}

func TestWebhookConfigureReal_NoAPIKeyIsAuthError(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"webhook", "configure", "--url", "https://example.com/hook"}, "")
	assertExitCode(t, 3, code)
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, stdout)
	}
	if env.Error.Code != "AUTH_ERROR" {
		t.Errorf("error.code = %q, want AUTH_ERROR", env.Error.Code)
	}
}

func TestWebhookTestReal_Success(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.webhookTestBody = `{"delivered":true,"status_code":200,"message":"ok"}`

	args := append(baseArgs(f, "test-key"), "webhook", "test")
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	assertGolden(t, "webhook_test_success.json", stdout)
}

func TestWebhookTestReal_DeliveryFailed(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.webhookTestBody = `{"delivered":false,"status_code":500,"message":"endpoint returned 500"}`

	args := append(baseArgs(f, "test-key"), "webhook", "test")
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	assertGolden(t, "webhook_test_delivery_failed.json", stdout)
}

func TestConfigExport(t *testing.T) {
	stdout, _, code := runCLI(t, []string{
		"--base-url", "https://api.example.test",
		"--environment", "sandbox",
		"--timeout", "5s",
		"--retries", "3",
		"config", "export",
	}, "")
	assertExitCode(t, 0, code)
	assertGolden(t, "config_export.json", stdout)
}

func TestConfigExport_WithAPIKeyFile(t *testing.T) {
	keyFile := writeTempKeyFile("sk_test_from_file")
	stdout, _, code := runCLI(t, []string{"--api-key-file", keyFile, "config", "export"}, "")
	assertExitCode(t, 0, code)
	if strings.Contains(stdout, "sk_test_from_file") {
		t.Fatal("config export must never print the raw api key value")
	}
	assertGolden(t, "config_export_with_key.json", stdout)
}

func TestAPIKeyFile_RejectsGroupReadablePermissions(t *testing.T) {
	f, err := os.CreateTemp("", "plaidly-cli-test-badperm-*")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("sk_leaky")
	_ = f.Close()
	if err := os.Chmod(f.Name(), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, _, code := runCLI(t, []string{"--api-key-file", f.Name(), "merchant", "get"}, "")
	assertExitCode(t, 2, code)
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, stdout)
	}
	if env.Error.Code != "USAGE_ERROR" {
		t.Errorf("error.code = %q, want USAGE_ERROR", env.Error.Code)
	}
}

func TestNoAPIKeyConfigured_RealCommandReturnsAuthError(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"merchant", "get"}, "")
	assertExitCode(t, 3, code)
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, stdout)
	}
	if env.Error.Code != "AUTH_ERROR" {
		t.Errorf("error.code = %q, want AUTH_ERROR", env.Error.Code)
	}
}

func TestEventVerify_RealLocalNoNetwork(t *testing.T) {
	payload := `{"event_type":"payment_session.completed","session_id":"sess_1","status":"completed","amount":10,"currency":"USDC","chain":"ethereum","network":"mainnet","timestamp":"2026-01-01T00:00:00Z"}`
	secret := "whsec_test_secret"
	sig := computeTestSignature(t, payload, secret)

	stdout, _, code := runCLI(t, []string{
		"event", "verify",
		"--signature", sig,
		"--secret", secret,
		"--tolerance-seconds", "31536000",
	}, payload)
	assertExitCode(t, 0, code)
	assertGolden(t, "event_verify_success.json", stdout)
}

func TestEventVerify_BadSignature(t *testing.T) {
	payload := `{"event_type":"payment_session.completed"}`
	stdout, _, code := runCLI(t, []string{
		"event", "verify",
		"--signature", "t=1,v1=deadbeef",
		"--secret", "whsec_wrong",
	}, payload)
	assertExitCode(t, 7, code)
	assertGoldenErrorShape(t, "event_verify_bad_signature.json", stdout, "VALIDATION_ERROR", 422)
}

func computeTestSignature(t *testing.T, payload, secret string) string {
	t.Helper()
	ts := fmt.Sprintf("%d", time.Now().Unix())
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts))
	mac.Write([]byte("."))
	mac.Write([]byte(payload))
	return fmt.Sprintf("t=%s,v1=%s", ts, hex.EncodeToString(mac.Sum(nil)))
}

func TestCheckoutSelectReal_Success(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.selectMethodBody = `{"session_id":"sess_1","merchant_id":"merchant_1","address":"0xDEADBEEF","status":"pending","expected_amount":10.5,"received_amount":0,"created_at":"2026-01-01T00:00:00Z","expires_at":"2026-01-01T00:15:00Z","updated_at":"2026-01-01T00:00:00Z","demo":false,"metadata":{},"paymentMethod":{"chain":"ethereum","token":"USDC","network":"mainnet","methodID":0}}`

	args := append(baseArgs(f, "test-key"),
		"checkout", "select",
		"--checkout-id", "sess_1",
		"--chain", "ethereum",
		"--token", "USDC",
		"--network", "mainnet",
	)
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	assertGolden(t, "checkout_select_success.json", stdout)
}

func TestCheckoutSelectReal_NoAPIKeyIsAuthError(t *testing.T) {
	stdout, _, code := runCLI(t, []string{
		"checkout", "select",
		"--checkout-id", "sess_1",
		"--chain", "ethereum",
		"--token", "USDC",
		"--network", "mainnet",
	}, "")
	assertExitCode(t, 3, code)
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, stdout)
	}
	if env.Error.Code != "AUTH_ERROR" {
		t.Errorf("error.code = %q, want AUTH_ERROR", env.Error.Code)
	}
}

func TestPaymentMethodPolicyUpdateReal_Success(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.policyUpdateBody = `{"environment":"sandbox","version":2,"updated_at":"2026-01-01T00:00:00Z","entries":[{"chain":"solana","network":"mainnet","token":"USDC","kind":"spl","enabled":true,"eligible":true,"effective":true}]}`

	args := append(baseArgs(f, "test-key"),
		"payment-method", "policy-update",
		"--enable-chain", "solana",
		"--enable-token", "USDC",
		"--enable-network", "mainnet",
	)
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 0, code)
	assertGolden(t, "payment_method_policy_update_success.json", stdout)
}

func TestMerchantRegistrationFlow_EndToEnd(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	f.requestEmailBody = `{"registration_intent_id":"intent_e2e_1","expires_at":"2026-01-01T00:15:00Z"}`
	f.confirmEmailBody = `{"registration_intent_id":"intent_e2e_1","verified":true}`
	f.powBody = `{"required":true,"algorithm_version":"sha256-leading-zero-bits-v1","challenge":"e2e-challenge","challenge_id":"chal_e2e_1","difficulty":4,"expires_at":"2026-01-01T00:15:00Z"}`
	f.registerBody = `{"id":"merchant_e2e_1","name":"E2E Merchant","created_at":"2026-01-01T00:00:00Z","api_key":"sk_sandbox_e2e","webhook_secret":"whsec_e2e","sandbox":true}`

	base := []string{"--base-url", f.srv.URL}

	stdout1, _, code1 := runCLI(t, append(append([]string{}, base...), "merchant", "register-request-email", "--email", "agent@example.com"), "")
	assertExitCode(t, 0, code1)
	assertGolden(t, "merchant_register_request_email_success.json", stdout1)

	stdout2, _, code2 := runCLI(t, append(append([]string{}, base...), "merchant", "register-confirm-email", "--registration-intent-id", "intent_e2e_1", "--code", "123456"), "")
	assertExitCode(t, 0, code2)
	assertGolden(t, "merchant_register_confirm_email_success.json", stdout2)

	stdout3, _, code3 := runCLI(t, append(append([]string{}, base...), "merchant", "register", "--name", "E2E Merchant", "--registration-intent-id", "intent_e2e_1", "--idempotency-key", "register-key-1"), "")
	assertExitCode(t, 0, code3)
	if !strings.Contains(stdout3, "sk_sandbox_e2e") {
		t.Errorf("register output should include the one-time api_key when piped: %s", stdout3)
	}
}

func TestMerchantRegister_MissingIntentID(t *testing.T) {
	stdout, _, code := runCLI(t, []string{"merchant", "register", "--name", "No Intent"}, "")
	assertExitCode(t, 7, code)
	assertGoldenErrorShape(t, "merchant_register_missing_intent.json", stdout, "VALIDATION_ERROR", 422)
}

func TestExitCode_Timeout(t *testing.T) {
	f := newFakeAPI()
	defer f.Close()
	slow := http.NewServeMux()
	slow.HandleFunc("/v1/me", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		}
	})
	slowSrv := httptest.NewServer(slow)
	defer slowSrv.Close()

	args := []string{"--base-url", slowSrv.URL, "--api-key-file", writeTempKeyFile("k"), "--timeout", "200ms", "merchant", "get"}
	stdout, _, code := runCLI(t, args, "")
	assertExitCode(t, 8, code)
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, stdout)
	}
	if env.Error.Code != "TIMEOUT" {
		t.Errorf("error.code = %q, want TIMEOUT", env.Error.Code)
	}
}
