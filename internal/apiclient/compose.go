package apiclient

import "context"

// MerchantGetter, MerchantRegisterer, and MerchantUpdater are composed into
// a MerchantClient because the three operations have different auth/real
// status: Get requires auth (real), Register is public (real, the
// registration "finalize" step), and Update has no real endpoint (mock).
type MerchantGetter interface {
	Get(ctx context.Context) (*Merchant, Meta, error)
}

type MerchantRegisterer interface {
	Register(ctx context.Context, in RegisterMerchantInput) (*Merchant, Meta, error)
}

type MerchantUpdater interface {
	Update(ctx context.Context, in UpdateMerchantInput) (*Merchant, Meta, error)
}

type merchantComposite struct {
	getter     MerchantGetter
	registerer MerchantRegisterer
	updater    MerchantUpdater
}

func ComposeMerchant(getter MerchantGetter, registerer MerchantRegisterer, updater MerchantUpdater) MerchantClient {
	return merchantComposite{getter: getter, registerer: registerer, updater: updater}
}

func (m merchantComposite) Get(ctx context.Context) (*Merchant, Meta, error) {
	return m.getter.Get(ctx)
}

func (m merchantComposite) Register(ctx context.Context, in RegisterMerchantInput) (*Merchant, Meta, error) {
	return m.registerer.Register(ctx, in)
}

func (m merchantComposite) Update(ctx context.Context, in UpdateMerchantInput) (*Merchant, Meta, error) {
	return m.updater.Update(ctx, in)
}

// CheckoutCreateGetter and CheckoutSelecter are composed because Create/Get
// require merchant auth while Select is public (the payer authorizes with
// knowledge of the intent id alone).
type CheckoutCreateGetter interface {
	Create(ctx context.Context, in CreateCheckoutInput) (*Checkout, Meta, error)
	Get(ctx context.Context, id string) (*Checkout, Meta, error)
}

type CheckoutSelecter interface {
	Select(ctx context.Context, in SelectCheckoutInput) (*Checkout, Meta, error)
}

type checkoutComposite struct {
	cg CheckoutCreateGetter
	s  CheckoutSelecter
}

func ComposeCheckout(cg CheckoutCreateGetter, s CheckoutSelecter) CheckoutClient {
	return checkoutComposite{cg: cg, s: s}
}

func (c checkoutComposite) Create(ctx context.Context, in CreateCheckoutInput) (*Checkout, Meta, error) {
	return c.cg.Create(ctx, in)
}

func (c checkoutComposite) Get(ctx context.Context, id string) (*Checkout, Meta, error) {
	return c.cg.Get(ctx, id)
}

func (c checkoutComposite) Select(ctx context.Context, in SelectCheckoutInput) (*Checkout, Meta, error) {
	return c.s.Select(ctx, in)
}
