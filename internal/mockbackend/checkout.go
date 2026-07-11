package mockbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

type CheckoutSelectAdapter struct{ b *Backend }

func NewCheckoutSelectAdapter(b *Backend) CheckoutSelectAdapter { return CheckoutSelectAdapter{b} }

func (a CheckoutSelectAdapter) Select(ctx context.Context, in apiclient.SelectCheckoutInput) (*apiclient.Checkout, apiclient.Meta, error) {
	return a.b.selectCheckout(ctx, in)
}

func (b *Backend) selectCheckout(ctx context.Context, in apiclient.SelectCheckoutInput) (*apiclient.Checkout, apiclient.Meta, error) {
	c, err := withIdempotency(b, "checkout.select", in.IdempotencyKey, in, func() (apiclient.Checkout, error) {
		now := b.now().Format(rfc3339)
		existing, ok := b.st.Checkouts[in.CheckoutID]
		var checkout apiclient.Checkout
		if ok {
			checkout = *existing
		} else {
			checkout = apiclient.Checkout{
				ID:         in.CheckoutID,
				MerchantID: merchantIDOrSeed(b),
				Status:     "pending",
				CreatedAt:  now,
				Demo:       true,
			}
		}
		checkout.PaymentMethod = in.PaymentMethod
		checkout.Status = "rail_selected"
		b.st.Checkouts[in.CheckoutID] = &checkout
		return checkout, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &c, b.meta(), nil
}
