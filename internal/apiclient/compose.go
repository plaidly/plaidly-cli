package apiclient

import "context"

type MerchantGetter interface {
	Get(ctx context.Context) (*Merchant, Meta, error)
}

type MerchantRegisterUpdater interface {
	Register(ctx context.Context, in RegisterMerchantInput) (*Merchant, Meta, error)
	Update(ctx context.Context, in UpdateMerchantInput) (*Merchant, Meta, error)
}

type merchantComposite struct {
	getter MerchantGetter
	ru     MerchantRegisterUpdater
}

func ComposeMerchant(getter MerchantGetter, ru MerchantRegisterUpdater) MerchantClient {
	return merchantComposite{getter: getter, ru: ru}
}

func (m merchantComposite) Get(ctx context.Context) (*Merchant, Meta, error) {
	return m.getter.Get(ctx)
}

func (m merchantComposite) Register(ctx context.Context, in RegisterMerchantInput) (*Merchant, Meta, error) {
	return m.ru.Register(ctx, in)
}

func (m merchantComposite) Update(ctx context.Context, in UpdateMerchantInput) (*Merchant, Meta, error) {
	return m.ru.Update(ctx, in)
}

type PaymentMethodLister interface {
	List(ctx context.Context) ([]PaymentMethod, Meta, error)
}

type PaymentMethodPolicyUpdater interface {
	PolicyUpdate(ctx context.Context, in UpdatePaymentMethodPolicyInput) (*PaymentMethodPolicy, Meta, error)
}

type paymentMethodComposite struct {
	lister  PaymentMethodLister
	updater PaymentMethodPolicyUpdater
}

func ComposePaymentMethod(lister PaymentMethodLister, updater PaymentMethodPolicyUpdater) PaymentMethodClient {
	return paymentMethodComposite{lister: lister, updater: updater}
}

func (p paymentMethodComposite) List(ctx context.Context) ([]PaymentMethod, Meta, error) {
	return p.lister.List(ctx)
}

func (p paymentMethodComposite) PolicyUpdate(ctx context.Context, in UpdatePaymentMethodPolicyInput) (*PaymentMethodPolicy, Meta, error) {
	return p.updater.PolicyUpdate(ctx, in)
}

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
