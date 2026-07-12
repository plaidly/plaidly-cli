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

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Standard VPS":        "standard-vps",
		"  leading/trailing ": "leading-trailing",
		"already-slugged":     "already-slugged",
		"":                    "",
	}
	for in, want := range cases {
		got := slugify(in)
		if want == "" {
			if got == "" {
				t.Errorf("slugify(%q) is empty, want a generated fallback", in)
			}
			continue
		}
		if got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStoreBackend_Create_DerivesSlugFromName(t *testing.T) {
	var lastBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/stores", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastBody)
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{
			"id":"store_1","merchant_id":"merchant_1","name":"VPS Shop","slug":"vps-shop","sandbox":true,
			"status":"draft","metadata":{},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"
		}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewStoreBackend(newTestClient(t, srv), Doer{Retries: 0})
	store, _, err := backend.Create(context.Background(), apiclient.CreateStoreInput{Name: "VPS Shop"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if store.Slug != "vps-shop" {
		t.Errorf("Slug = %q, want vps-shop", store.Slug)
	}
	if slug, _ := lastBody["slug"].(string); slug != "vps-shop" {
		t.Errorf("request slug = %q, want a derived slug", slug)
	}
}

func TestStoreBackend_Create_ExplicitSlug(t *testing.T) {
	var lastBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/stores", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastBody)
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"id":"store_1","merchant_id":"merchant_1","name":"VPS Shop","slug":"custom-slug","sandbox":true,"status":"draft","metadata":{},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewStoreBackend(newTestClient(t, srv), Doer{Retries: 0})
	_, _, err := backend.Create(context.Background(), apiclient.CreateStoreInput{Name: "VPS Shop", Slug: "custom-slug"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if slug, _ := lastBody["slug"].(string); slug != "custom-slug" {
		t.Errorf("request slug = %q, want custom-slug", slug)
	}
}

func TestStoreBackend_Get_Conflict(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/stores/store_missing", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		_, _ = w.Write([]byte(`{"code":"not_found","message":"store not found"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewStoreBackend(newTestClient(t, srv), Doer{Retries: 0})
	_, _, err := backend.Get(context.Background(), "store_missing")
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestCatalogItemBackend_Product_Create(t *testing.T) {
	var lastBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/products", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastBody)
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{
			"id":"product_1","store_id":"store_1","name":"Standard VPS","slug":"standard-vps",
			"fulfillment_type":"provisioned_resource","sandbox":true,"status":"draft","metadata":{},
			"version":1,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"
		}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewCatalogItemBackend(newTestClient(t, srv), Doer{Retries: 0}, catalogKindProduct)
	item, _, err := backend.Create(context.Background(), apiclient.CreateCatalogItemInput{
		StoreID:         "store_1",
		Name:            "Standard VPS",
		FulfillmentType: "provisioned_resource",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if item.Kind != "product" {
		t.Errorf("Kind = %q, want product", item.Kind)
	}
	if storeID, _ := lastBody["store_id"].(string); storeID != "store_1" {
		t.Errorf("request store_id = %q, want store_1", storeID)
	}
}

func TestCatalogItemBackend_Plan_Create_UsesProductIdField(t *testing.T) {
	var lastBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/plans", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastBody)
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{
			"id":"plan_1","product_id":"product_1","name":"Standard VPS Monthly","slug":"standard-vps-monthly",
			"sandbox":true,"status":"draft","metadata":{},"version":1,
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"
		}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewCatalogItemBackend(newTestClient(t, srv), Doer{Retries: 0}, catalogKindPlan)
	item, _, err := backend.Create(context.Background(), apiclient.CreateCatalogItemInput{
		StoreID: "product_1",
		Name:    "Standard VPS Monthly",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if item.Kind != "plan" {
		t.Errorf("Kind = %q, want plan", item.Kind)
	}
	if item.StoreID != "product_1" {
		t.Errorf("StoreID = %q, want product_1 (plan's parent product)", item.StoreID)
	}
	if productID, _ := lastBody["product_id"].(string); productID != "product_1" {
		t.Errorf("request product_id = %q, want product_1", productID)
	}
}

func TestPriceBackend_Create_AmountIsSubunits(t *testing.T) {
	var lastBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/prices", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &lastBody)
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{
			"id":"price_1","plan_id":"plan_1","amount_subunits":"1000000","currency_or_token":"USDC",
			"sandbox":true,"status":"draft","metadata":{},"version":1,
			"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z",
			"allowed_payment_methods":["solana:mainnet:USDC"]
		}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	backend := NewPriceBackend(newTestClient(t, srv), Doer{Retries: 0})
	price, _, err := backend.Create(context.Background(), apiclient.CreatePriceInput{
		ProductID:      "plan_1",
		Amount:         1000000,
		Currency:       "USDC",
		AcceptedAssets: []apiclient.Asset{{Chain: "solana", Network: "mainnet", Token: "USDC"}},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if price.Amount != 1000000 {
		t.Errorf("Amount = %v, want 1000000", price.Amount)
	}
	if price.Availability != "sandbox" {
		t.Errorf("Availability = %q, want sandbox", price.Availability)
	}
	if len(price.AcceptedAssets) != 1 || price.AcceptedAssets[0].Chain != "solana" {
		t.Errorf("AcceptedAssets = %+v, want one solana entry", price.AcceptedAssets)
	}
	if amountSubunits, _ := lastBody["amount_subunits"].(string); amountSubunits != "1000000" {
		t.Errorf("request amount_subunits = %q, want 1000000", amountSubunits)
	}
	if planID, _ := lastBody["plan_id"].(string); planID != "plan_1" {
		t.Errorf("request plan_id = %q, want plan_1", planID)
	}
}

func TestIdentitiesFromAssetsRoundTrip(t *testing.T) {
	assets := []apiclient.Asset{{Chain: "solana", Network: "mainnet", Token: "USDC"}}
	ids := identitiesFromAssets(assets)
	if len(ids) != 1 || ids[0] != "solana:mainnet:USDC" {
		t.Fatalf("identitiesFromAssets = %v, want [solana:mainnet:USDC]", ids)
	}
	back := assetsFromIdentities(ids)
	if len(back) != 1 || back[0] != assets[0] {
		t.Fatalf("assetsFromIdentities(%v) = %+v, want %+v", ids, back, assets)
	}
}
