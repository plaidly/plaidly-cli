package cli

import (
	"context"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

const missingAPIKeyMessage = "no API key configured: supply --api-key-stdin, --api-key-file, or PLAIDLY_API_KEY"

type unauthenticatedMerchantGetter struct{}

func (unauthenticatedMerchantGetter) Get(ctx context.Context) (*apiclient.Merchant, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedPaymentMethodBackend struct{}

func (unauthenticatedPaymentMethodBackend) List(ctx context.Context) ([]apiclient.PaymentMethod, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedPaymentMethodBackend) PolicyGet(ctx context.Context) (*apiclient.PaymentMethodPolicyState, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedPaymentMethodBackend) PolicyUpdate(ctx context.Context, in apiclient.UpdatePaymentMethodPolicyInput) (*apiclient.PaymentMethodPolicyState, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedCheckoutCreateGetter struct{}

func (unauthenticatedCheckoutCreateGetter) Create(ctx context.Context, in apiclient.CreateCheckoutInput) (*apiclient.Checkout, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedCheckoutCreateGetter) Get(ctx context.Context, id string) (*apiclient.Checkout, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedWalletBackend struct{}

func (unauthenticatedWalletBackend) List(ctx context.Context) ([]apiclient.Wallet, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedWalletBackend) Get(ctx context.Context, id string) (*apiclient.Wallet, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedCredentialsBackend struct{}

func (unauthenticatedCredentialsBackend) Rotate(ctx context.Context, in apiclient.RotateCredentialInput) (*apiclient.Merchant, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedCredentialsBackend) Revoke(ctx context.Context, in apiclient.RevokeCredentialInput) (*apiclient.Merchant, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedCredentialsBackend) Status(ctx context.Context) (*apiclient.CredentialStatus, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedWebhookBackend struct{}

func (unauthenticatedWebhookBackend) Configure(ctx context.Context, in apiclient.ConfigureWebhookInput) (*apiclient.Merchant, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedWebhookBackend) Test(ctx context.Context, in apiclient.TestWebhookInput) (*apiclient.WebhookTestResult, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedStoreBackend struct{}

func (unauthenticatedStoreBackend) Create(ctx context.Context, in apiclient.CreateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedStoreBackend) Get(ctx context.Context, id string) (*apiclient.Store, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedStoreBackend) Update(ctx context.Context, in apiclient.UpdateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedStoreBackend) Delete(ctx context.Context, in apiclient.ResourceIDInput) (apiclient.Meta, error) {
	return apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedStoreBackend) List(ctx context.Context, in apiclient.CatalogListInput) (*apiclient.StoreList, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedStoreBackend) Publish(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Store, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedStoreBackend) Archive(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Store, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedProductBackend struct{}

func (unauthenticatedProductBackend) Create(ctx context.Context, in apiclient.CreateProductInput) (*apiclient.Product, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedProductBackend) Get(ctx context.Context, id string) (*apiclient.Product, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedProductBackend) Update(ctx context.Context, in apiclient.UpdateProductInput) (*apiclient.Product, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedProductBackend) Delete(ctx context.Context, in apiclient.ResourceIDInput) (apiclient.Meta, error) {
	return apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedProductBackend) List(ctx context.Context, storeID string, in apiclient.CatalogListInput) (*apiclient.ProductList, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedProductBackend) Publish(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Product, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedProductBackend) Archive(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Product, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedPlanBackend struct{}

func (unauthenticatedPlanBackend) Create(ctx context.Context, in apiclient.CreatePlanInput) (*apiclient.Plan, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPlanBackend) Get(ctx context.Context, id string) (*apiclient.Plan, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPlanBackend) Update(ctx context.Context, in apiclient.UpdatePlanInput) (*apiclient.Plan, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPlanBackend) Delete(ctx context.Context, in apiclient.ResourceIDInput) (apiclient.Meta, error) {
	return apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPlanBackend) List(ctx context.Context, productID string, in apiclient.CatalogListInput) (*apiclient.PlanList, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPlanBackend) Publish(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Plan, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPlanBackend) Archive(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Plan, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedPriceBackend struct{}

func (unauthenticatedPriceBackend) Create(ctx context.Context, in apiclient.CreatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPriceBackend) Get(ctx context.Context, id string) (*apiclient.Price, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPriceBackend) Update(ctx context.Context, in apiclient.UpdatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPriceBackend) Delete(ctx context.Context, in apiclient.ResourceIDInput) (apiclient.Meta, error) {
	return apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPriceBackend) List(ctx context.Context, planID string, in apiclient.CatalogListInput) (*apiclient.PriceList, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPriceBackend) Publish(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Price, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
func (unauthenticatedPriceBackend) Archive(ctx context.Context, in apiclient.ResourceIDInput) (*apiclient.Price, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
