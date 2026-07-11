package mockbackend

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

type PaymentMethodPolicyAdapter struct{ b *Backend }

func NewPaymentMethodPolicyAdapter(b *Backend) PaymentMethodPolicyAdapter {
	return PaymentMethodPolicyAdapter{b}
}

func (a PaymentMethodPolicyAdapter) PolicyUpdate(ctx context.Context, in apiclient.UpdatePaymentMethodPolicyInput) (*apiclient.PaymentMethodPolicy, apiclient.Meta, error) {
	return a.b.updatePaymentMethodPolicy(ctx, in)
}

func (b *Backend) updatePaymentMethodPolicy(ctx context.Context, in apiclient.UpdatePaymentMethodPolicyInput) (*apiclient.PaymentMethodPolicy, apiclient.Meta, error) {
	p, err := withIdempotency(b, "paymentmethod.policy_update", in.IdempotencyKey, in, func() (apiclient.PaymentMethodPolicy, error) {
		policy := apiclient.PaymentMethodPolicy{
			Enabled:   in.Enabled,
			Disabled:  in.Disabled,
			UpdatedAt: b.now().Format(rfc3339),
		}
		b.st.PaymentPolicy = &policy
		return policy, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &p, b.meta(), nil
}
