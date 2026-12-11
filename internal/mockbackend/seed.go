package mockbackend

import "github.com/plaidly/plaidly-cli/internal/apiclient"

// seed provisions the mock merchant record that `merchant update` mutates
// (there is no real update endpoint today). Every other seed fixture this
// file used to provision (webhook, credentials, stores, products, plans,
// prices, payment policy) is gone along with the mock adapters they backed
// — see DEPENDENCIES.md.
func (b *Backend) seed() {
	now := b.now().Format(rfc3339)

	b.st.Merchant = &apiclient.Merchant{
		ID:         "merchant_seed_0001",
		Name:       "Seed Sandbox Merchant",
		Email:      "sandbox-merchant@example.com",
		Sandbox:    true,
		WebhookURL: "https://example.com/webhooks/plaidly",
		CreatedAt:  now,
	}
}

const rfc3339 = "2006-01-02T15:04:05Z07:00"
