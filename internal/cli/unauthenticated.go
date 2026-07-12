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

type unauthenticatedPaymentMethodLister struct{}

func (unauthenticatedPaymentMethodLister) List(ctx context.Context) ([]apiclient.PaymentMethod, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedCheckoutCreateGetter struct{}

func (unauthenticatedCheckoutCreateGetter) Create(ctx context.Context, in apiclient.CreateCheckoutInput) (*apiclient.Checkout, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedCheckoutCreateGetter) Get(ctx context.Context, id string) (*apiclient.Checkout, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedCheckoutSelecter struct{}

func (unauthenticatedCheckoutSelecter) Select(ctx context.Context, in apiclient.SelectCheckoutInput) (*apiclient.Checkout, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedPaymentMethodPolicyUpdater struct{}

func (unauthenticatedPaymentMethodPolicyUpdater) PolicyUpdate(ctx context.Context, in apiclient.UpdatePaymentMethodPolicyInput) (*apiclient.PaymentMethodPolicy, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedWalletBackend struct{}

func (unauthenticatedWalletBackend) List(ctx context.Context) ([]apiclient.Wallet, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedWalletBackend) Get(ctx context.Context, id string) (*apiclient.Wallet, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedWebhookBackend struct{}

func (unauthenticatedWebhookBackend) Configure(ctx context.Context, in apiclient.ConfigureWebhookInput) (*apiclient.WebhookConfig, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedWebhookBackend) Test(ctx context.Context, in apiclient.TestWebhookInput) (*apiclient.WebhookTestResult, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

type unauthenticatedCredentialsBackend struct{}

func (unauthenticatedCredentialsBackend) Rotate(ctx context.Context, in apiclient.RotateCredentialInput) (*apiclient.RotatedCredential, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedCredentialsBackend) Revoke(ctx context.Context, in apiclient.RevokeCredentialInput) (*apiclient.Credential, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}

func (unauthenticatedCredentialsBackend) List(ctx context.Context) ([]apiclient.Credential, apiclient.Meta, error) {
	return nil, apiclient.Meta{}, apierror.Auth(missingAPIKeyMessage)
}
