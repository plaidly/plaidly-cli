package apiclient

import "context"

type MerchantClient interface {
	Register(ctx context.Context, in RegisterMerchantInput) (*Merchant, Meta, error)
	Get(ctx context.Context) (*Merchant, Meta, error)
	Update(ctx context.Context, in UpdateMerchantInput) (*Merchant, Meta, error)
}

// RegistrationClient covers the network-calling steps of the multi-step,
// non-interactive-safe registration flow. The pure-local proof-of-work
// solve step lives on ProofOfWorkSolver instead, since it makes no network
// call.
type RegistrationClient interface {
	RequestEmailVerification(ctx context.Context, in RequestEmailVerificationInput) (*EmailVerificationChallenge, Meta, error)
	ConfirmEmailVerification(ctx context.Context, in ConfirmEmailVerificationInput) (*EmailVerificationConfirmation, Meta, error)
	RequestProofOfWork(ctx context.Context, in RequestProofOfWorkInput) (*ProofOfWorkChallenge, Meta, error)
}

// ProofOfWorkSolver is pure local computation (no network call), mirroring
// how EventClient.Verify is local HMAC verification rather than an API call.
type ProofOfWorkSolver interface {
	Solve(ctx context.Context, in SolveProofOfWorkInput) (*ProofOfWorkSolution, Meta, error)
}

type WebhookClient interface {
	Configure(ctx context.Context, in ConfigureWebhookInput) (*Merchant, Meta, error)
	Test(ctx context.Context, in TestWebhookInput) (*WebhookTestResult, Meta, error)
}

type CredentialsClient interface {
	Rotate(ctx context.Context, in RotateCredentialInput) (*Merchant, Meta, error)
	Revoke(ctx context.Context, in RevokeCredentialInput) (*Merchant, Meta, error)
	Status(ctx context.Context) (*CredentialStatus, Meta, error)
}

type StoreClient interface {
	Create(ctx context.Context, in CreateStoreInput) (*Store, Meta, error)
	Get(ctx context.Context, id string) (*Store, Meta, error)
	Update(ctx context.Context, in UpdateStoreInput) (*Store, Meta, error)
	Delete(ctx context.Context, in ResourceIDInput) (Meta, error)
	List(ctx context.Context, in CatalogListInput) (*StoreList, Meta, error)
	Publish(ctx context.Context, in ResourceIDInput) (*Store, Meta, error)
	Archive(ctx context.Context, in ResourceIDInput) (*Store, Meta, error)
}

type ProductClient interface {
	Create(ctx context.Context, in CreateProductInput) (*Product, Meta, error)
	Get(ctx context.Context, id string) (*Product, Meta, error)
	Update(ctx context.Context, in UpdateProductInput) (*Product, Meta, error)
	Delete(ctx context.Context, in ResourceIDInput) (Meta, error)
	List(ctx context.Context, storeID string, in CatalogListInput) (*ProductList, Meta, error)
	Publish(ctx context.Context, in ResourceIDInput) (*Product, Meta, error)
	Archive(ctx context.Context, in ResourceIDInput) (*Product, Meta, error)
}

type PlanClient interface {
	Create(ctx context.Context, in CreatePlanInput) (*Plan, Meta, error)
	Get(ctx context.Context, id string) (*Plan, Meta, error)
	Update(ctx context.Context, in UpdatePlanInput) (*Plan, Meta, error)
	Delete(ctx context.Context, in ResourceIDInput) (Meta, error)
	List(ctx context.Context, productID string, in CatalogListInput) (*PlanList, Meta, error)
	Publish(ctx context.Context, in ResourceIDInput) (*Plan, Meta, error)
	Archive(ctx context.Context, in ResourceIDInput) (*Plan, Meta, error)
}

type PriceClient interface {
	Create(ctx context.Context, in CreatePriceInput) (*Price, Meta, error)
	Get(ctx context.Context, id string) (*Price, Meta, error)
	Update(ctx context.Context, in UpdatePriceInput) (*Price, Meta, error)
	Delete(ctx context.Context, in ResourceIDInput) (Meta, error)
	List(ctx context.Context, planID string, in CatalogListInput) (*PriceList, Meta, error)
	Publish(ctx context.Context, in ResourceIDInput) (*Price, Meta, error)
	Archive(ctx context.Context, in ResourceIDInput) (*Price, Meta, error)
}

// CatalogDiscoveryClient covers the public buyer-agent discovery endpoints:
// browsing a merchant's published catalog and resolving a published price
// into a checkout intent. Bonus scope beyond BDT-542/BDT-223's merchant-side
// CRUD, wired because it materially helps the "buyer agent discovers a
// product and pays for it" acceptance criterion.
type CatalogDiscoveryClient interface {
	ListProducts(ctx context.Context, in ListCatalogProductsInput) (*CatalogProductList, Meta, error)
	GetProduct(ctx context.Context, productID string) (*CatalogDiscoveryProduct, Meta, error)
	ResolveCheckoutIntent(ctx context.Context, priceID string) (*CatalogCheckoutIntent, Meta, error)
}

type PaymentMethodClient interface {
	List(ctx context.Context) ([]PaymentMethod, Meta, error)
	PolicyGet(ctx context.Context) (*PaymentMethodPolicyState, Meta, error)
	PolicyUpdate(ctx context.Context, in UpdatePaymentMethodPolicyInput) (*PaymentMethodPolicyState, Meta, error)
}

type CheckoutClient interface {
	Create(ctx context.Context, in CreateCheckoutInput) (*Checkout, Meta, error)
	Get(ctx context.Context, id string) (*Checkout, Meta, error)
	Select(ctx context.Context, in SelectCheckoutInput) (*Checkout, Meta, error)
}

type EventClient interface {
	Verify(ctx context.Context, in VerifyEventInput) (*Event, Meta, error)
}

type WalletClient interface {
	List(ctx context.Context) ([]Wallet, Meta, error)
	Get(ctx context.Context, id string) (*Wallet, Meta, error)
}

type DiscoveryClient interface {
	Discover(ctx context.Context) (*DiscoveryDocument, Meta, error)
}
