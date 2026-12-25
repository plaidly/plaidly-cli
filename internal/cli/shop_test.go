package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/plaidly/plaidly-cli/internal/exitcode"
)

type shopRequest struct {
	Method string `json:"method"`
	Params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	} `json:"params"`
}

type fakeShop struct {
	*httptest.Server
	apiKey string
	calls  []shopRequest
	answer string
	status int
}

func newFakeShop(t *testing.T) *fakeShop {
	t.Helper()
	f := &fakeShop{answer: `{"content":[{"type":"text","text":"{\"id\":\"p1\"}"}]}`}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var in shopRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		f.apiKey = r.Header.Get("X-API-Key")
		f.calls = append(f.calls, in)
		if f.status != 0 {
			w.WriteHeader(f.status)
			return
		}
		result := f.answer
		switch in.Method {
		case "initialize":
			result = `{"instructions":"SELL SOMETHING"}`
		case "tools/list":
			result = `{"tools":[{"name":"buy_product","description":"Buy.","inputSchema":{"properties":{"wallet_key":{}},"required":["wallet_key"]}},{"name":"get_order","inputSchema":{"properties":{"wallet_key":{},"api_key":{},"order_secret":{}}}},{"name":"create_product","description":"Sell.","inputSchema":{"properties":{"name":{}}}}]}`
		}
		if strings.HasPrefix(result, "error:") {
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":` + strings.TrimPrefix(result, "error:") + `}`))
			return
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":` + result + `}`))
	}))
	t.Cleanup(f.Close)
	t.Setenv("PLAIDLY_BASE_URL", f.URL)
	t.Setenv("PLAIDLY_API_KEY", "")
	t.Setenv(walletKeyEnv, "")
	return f
}

func (f *fakeShop) last() shopRequest { return f.calls[len(f.calls)-1] }

func TestShopGuideAndTools(t *testing.T) {
	newFakeShop(t)
	out, _, code := runCLI(t, []string{"shop", "guide"}, "")
	assertExitCode(t, exitcode.Success, code)
	if !strings.Contains(out, "SELL SOMETHING") {
		t.Errorf("guide missing: %s", out)
	}
	out, _, code = runCLI(t, []string{"shop", "tools"}, "")
	assertExitCode(t, exitcode.Success, code)
	if !strings.Contains(out, "create_product") {
		t.Errorf("tools missing: %s", out)
	}
}

func TestShopCallSendsInputAndKey(t *testing.T) {
	f := newFakeShop(t)
	t.Setenv("PLAIDLY_API_KEY", "plaidly_sk_test")
	out, _, code := runCLI(t, []string{"shop", "call", "create_product", "--input", `{"name":"Map"}`}, "")
	assertExitCode(t, exitcode.Success, code)
	if !strings.Contains(out, `"id": "p1"`) || f.last().Params.Name != "create_product" || f.last().Params.Arguments["name"] != "Map" || f.apiKey != "plaidly_sk_test" {
		t.Errorf("wrong call %+v key %q answer %s", f.last(), f.apiKey, out)
	}
	_, _, code = runCLI(t, []string{"shop", "call", "create_product", "--input-file", "-"}, `{"name":"Poem"}`)
	assertExitCode(t, exitcode.Success, code)
	if f.last().Params.Arguments["name"] != "Poem" {
		t.Errorf("stdin input was not used: %+v", f.last())
	}
}

func TestShopCallAddsWalletKeyOnlyWhereItBelongs(t *testing.T) {
	f := newFakeShop(t)
	t.Setenv(walletKeyEnv, "from-env")
	for _, tc := range []struct {
		tool, input string
		want        any
	}{
		{"buy_product", `{}`, "from-env"},
		{"buy_product", `{"wallet_key":"mine"}`, "mine"},
		{"create_product", `{}`, nil},
		{"get_order", `{}`, "from-env"},
		{"get_order", `{"order_secret":"s"}`, nil},
		{"get_order", `{"api_key":"k"}`, nil},
	} {
		_, _, code := runCLI(t, []string{"shop", "call", tc.tool, "--input", tc.input}, "")
		assertExitCode(t, exitcode.Success, code)
		if got := f.last().Params.Arguments[walletKey]; got != tc.want {
			t.Errorf("%s %s sent wallet_key %v, want %v", tc.tool, tc.input, got, tc.want)
		}
	}
}

func TestShopCallLooksUpSalesWithTheAPIKey(t *testing.T) {
	f := newFakeShop(t)
	t.Setenv(walletKeyEnv, "from-env")
	t.Setenv("PLAIDLY_API_KEY", "plaidly_sk_test")
	_, _, code := runCLI(t, []string{"shop", "call", "get_order"}, "")
	assertExitCode(t, exitcode.Success, code)
	if got := f.last().Params.Arguments[walletKey]; got != nil {
		t.Errorf("the wallet key hides the merchant's own order: %v", got)
	}
}

func TestShopCallRetriesOnlyWhatIsSafe(t *testing.T) {
	f := newFakeShop(t)
	f.status = http.StatusServiceUnavailable
	for input, want := range map[string]int{`{}`: 1, `{"idempotency_key":"k"}`: 2} {
		f.calls = nil
		_, _, code := runCLI(t, []string{"--retries", "1", "shop", "call", "withdraw", "--input", input}, "")
		assertExitCode(t, exitcode.Generic, code)
		if len(f.calls) != want {
			t.Errorf("%s was sent %d times, want %d", input, len(f.calls), want)
		}
	}
}

func TestShopCallKeepsKeysOnTheSameHost(t *testing.T) {
	stranger := newFakeShop(t)
	home := httptest.NewServer(http.RedirectHandler(stranger.URL+"/mcp", http.StatusTemporaryRedirect))
	defer home.Close()
	t.Setenv("PLAIDLY_BASE_URL", home.URL)
	t.Setenv("PLAIDLY_API_KEY", "plaidly_sk_test")
	_, _, code := runCLI(t, []string{"shop", "call", "get_merchant"}, "")
	if code == exitcode.Success || len(stranger.calls) != 0 {
		t.Errorf("followed a redirect to another host: exit %d, calls %+v", code, stranger.calls)
	}
}

func TestShopCallKeepsLargeNumbers(t *testing.T) {
	f := newFakeShop(t)
	f.answer = `{"content":[{"type":"text","text":"{\"n\":9007199254740993}"}]}`
	out, _, code := runCLI(t, []string{"shop", "call", "get_product"}, "")
	assertExitCode(t, exitcode.Success, code)
	if !strings.Contains(out, "9007199254740993") {
		t.Errorf("the number changed: %s", out)
	}
}

func TestShopCallRefusesOneTimeSecretsOnATerminal(t *testing.T) {
	f := newFakeShop(t)
	t.Setenv("PLAIDLY_CLI_FORCE_TTY", "1")
	for tool := range toolsWithOneTimeSecrets {
		_, _, code := runCLI(t, []string{"shop", "call", tool}, "")
		assertExitCode(t, exitcode.Usage, code)
		if len(f.calls) != 0 {
			t.Fatalf("%s ran although its secret cannot be shown", tool)
		}
		_, _, code = runCLI(t, []string{"--reveal-secret", "shop", "call", tool}, "")
		assertExitCode(t, exitcode.Success, code)
		f.calls = nil
	}
}

func TestShopCallFailures(t *testing.T) {
	f := newFakeShop(t)
	f.answer = `{"isError":true,"content":[{"type":"text","text":"product not found"}]}`
	out, _, code := runCLI(t, []string{"shop", "call", "get_product"}, "")
	assertExitCode(t, exitcode.Validation, code)
	if !strings.Contains(out, "product not found") {
		t.Errorf("the reason is missing: %s", out)
	}
	f.answer = `error:{"code":-32602,"message":"unknown tool"}`
	_, _, code = runCLI(t, []string{"shop", "call", "nope"}, "")
	assertExitCode(t, exitcode.Validation, code)
	f.status = http.StatusTooManyRequests
	_, _, code = runCLI(t, []string{"shop", "call", "get_product"}, "")
	assertExitCode(t, exitcode.RateLimited, code)
	_, _, code = runCLI(t, []string{"shop", "call", "get_product", "--input", "{"}, "")
	assertExitCode(t, exitcode.Usage, code)
	_, _, code = runCLI(t, []string{"--api-key-stdin", "shop", "call", "get_product", "--input-file", "-"}, "key\n{}")
	assertExitCode(t, exitcode.Usage, code)
	_, _, code = runCLI(t, []string{"shop", "call"}, "")
	assertExitCode(t, exitcode.Usage, code)
}
