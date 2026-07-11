package mockbackend

import "github.com/plaidly/plaidly-cli/internal/apiclient"

func (b *Backend) seed() {
	now := b.now().Format(rfc3339)

	merchantID := "merchant_seed_0001"
	b.st.Merchant = &apiclient.Merchant{
		ID:          merchantID,
		Name:        "Seed Sandbox Merchant",
		Email:       "sandbox-merchant@example.com",
		Environment: "sandbox",
		WebhookURL:  "https://example.com/webhooks/plaidly",
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	b.st.Webhook = &apiclient.WebhookConfig{
		MerchantID: merchantID,
		URL:        "https://example.com/webhooks/plaidly",
		Status:     "configured",
		UpdatedAt:  now,
	}

	b.st.Credentials["cred_seed_api_key"] = &apiclient.Credential{
		ID:        "cred_seed_api_key",
		Type:      "api_key",
		CreatedAt: now,
	}
	b.st.Credentials["cred_seed_webhook_secret"] = &apiclient.Credential{
		ID:        "cred_seed_webhook_secret",
		Type:      "webhook_secret",
		CreatedAt: now,
	}

	storeID := "store_seed_0001"
	b.st.Stores[storeID] = &apiclient.Store{
		ID:          storeID,
		MerchantID:  merchantID,
		Name:        "vps-shop",
		DisplayName: "VPS Shop",
		Branding:    map[string]any{"logo_url": "https://example.com/logo.png", "theme": "dark"},
		ReturnURL:   "https://vps-shop.example.com/return",
		Locale:      "en-US",
		Metadata:    map[string]any{"seeded": true},
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	productID := "product_seed_0001"
	b.st.Products[productID] = &apiclient.CatalogItem{
		ID:              productID,
		StoreID:         storeID,
		Kind:            "product",
		Name:            "Standard VPS",
		Description:     "2 vCPU / 4GB RAM / 80GB SSD",
		FulfillmentType: "provisioned_resource",
		Status:          "published",
		Metadata:        map[string]any{"region": "eu-central"},
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	planID := "plan_seed_0001"
	b.st.Plans[planID] = &apiclient.CatalogItem{
		ID:              planID,
		StoreID:         storeID,
		Kind:            "plan",
		Name:            "Standard VPS Monthly",
		Description:     "Recurring monthly billing for Standard VPS",
		FulfillmentType: "subscription",
		Status:          "published",
		Metadata:        map[string]any{"product_id": productID},
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	priceID := "price_seed_0001"
	b.st.Prices[priceID] = &apiclient.Price{
		ID:        priceID,
		ProductID: planID,
		Amount:    9.99,
		Currency:  "USDC",
		Duration:  "P30D",
		AcceptedAssets: []apiclient.Asset{
			{Chain: "solana", Token: "USDC", Network: "mainnet"},
			{Chain: "ethereum", Token: "USDC", Network: "mainnet"},
		},
		Availability: "sandbox",
		Status:       "published",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	b.st.PaymentPolicy = &apiclient.PaymentMethodPolicy{
		Enabled: []apiclient.Asset{
			{Chain: "solana", Token: "USDC", Network: "mainnet"},
			{Chain: "ethereum", Token: "USDC", Network: "mainnet"},
		},
		UpdatedAt: now,
	}
}

const rfc3339 = "2006-01-02T15:04:05Z07:00"
