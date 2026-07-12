package apiclient

import "context"

type MerchantClient interface {
	Register(ctx context.Context, in RegisterMerchantInput) (*Merchant, Meta, error)
	Get(ctx context.Context) (*Merchant, Meta, error)
	Update(ctx context.Context, in UpdateMerchantInput) (*Merchant, Meta, error)
}

type WebhookClient interface {
	Configure(ctx context.Context, in ConfigureWebhookInput) (*WebhookConfig, Meta, error)
	Test(ctx context.Context, in TestWebhookInput) (*WebhookTestResult, Meta, error)
}

type CredentialsClient interface {
	Rotate(ctx context.Context, in RotateCredentialInput) (*RotatedCredential, Meta, error)
	Revoke(ctx context.Context, in RevokeCredentialInput) (*Credential, Meta, error)
	List(ctx context.Context) ([]Credential, Meta, error)
}

type StoreClient interface {
	Create(ctx context.Context, in CreateStoreInput) (*Store, Meta, error)
	Get(ctx context.Context, id string) (*Store, Meta, error)
	Update(ctx context.Context, in UpdateStoreInput) (*Store, Meta, error)
	Delete(ctx context.Context, in DeleteStoreInput) (Meta, error)
	List(ctx context.Context) ([]Store, Meta, error)
}

type ProductClient interface {
	Create(ctx context.Context, in CreateCatalogItemInput) (*CatalogItem, Meta, error)
	Get(ctx context.Context, id string) (*CatalogItem, Meta, error)
	Update(ctx context.Context, in UpdateCatalogItemInput) (*CatalogItem, Meta, error)
	Delete(ctx context.Context, in DeleteCatalogItemInput) (Meta, error)
	List(ctx context.Context, storeID string) ([]CatalogItem, Meta, error)
	Publish(ctx context.Context, in TransitionCatalogItemInput) (*CatalogItem, Meta, error)
	Archive(ctx context.Context, in TransitionCatalogItemInput) (*CatalogItem, Meta, error)
}

type PlanClient interface {
	Create(ctx context.Context, in CreateCatalogItemInput) (*CatalogItem, Meta, error)
	Get(ctx context.Context, id string) (*CatalogItem, Meta, error)
	Update(ctx context.Context, in UpdateCatalogItemInput) (*CatalogItem, Meta, error)
	Delete(ctx context.Context, in DeleteCatalogItemInput) (Meta, error)
	List(ctx context.Context, storeID string) ([]CatalogItem, Meta, error)
	Publish(ctx context.Context, in TransitionCatalogItemInput) (*CatalogItem, Meta, error)
	Archive(ctx context.Context, in TransitionCatalogItemInput) (*CatalogItem, Meta, error)
}

type PriceClient interface {
	Create(ctx context.Context, in CreatePriceInput) (*Price, Meta, error)
	Get(ctx context.Context, id string) (*Price, Meta, error)
	Update(ctx context.Context, in UpdatePriceInput) (*Price, Meta, error)
	Delete(ctx context.Context, in DeletePriceInput) (Meta, error)
	List(ctx context.Context, productID string) ([]Price, Meta, error)
	Publish(ctx context.Context, in TransitionPriceInput) (*Price, Meta, error)
	Archive(ctx context.Context, in TransitionPriceInput) (*Price, Meta, error)
}

type PaymentMethodClient interface {
	List(ctx context.Context) ([]PaymentMethod, Meta, error)
	PolicyUpdate(ctx context.Context, in UpdatePaymentMethodPolicyInput) (*PaymentMethodPolicy, Meta, error)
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

type RegistrationClient interface {
	RequestEmail(ctx context.Context, in RequestEmailVerificationInput) (*EmailVerificationIntent, Meta, error)
	ConfirmEmail(ctx context.Context, in ConfirmEmailVerificationInput) (*EmailVerificationConfirmation, Meta, error)
}
