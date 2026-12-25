package cli

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	plaidly "github.com/plaidly/plaidly-go"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
	"github.com/plaidly/plaidly-cli/internal/mockbackend"
	"github.com/plaidly/plaidly-cli/internal/sdkbackend"
	"github.com/plaidly/plaidly-cli/internal/secretsrc"
	"github.com/plaidly/plaidly-cli/internal/shopbackend"
)

const defaultBaseURL = "https://api.plaidly.io"

const bootstrapAPIKeyPlaceholder = "plaidly-cli-registration-bootstrap"

type GlobalConfig struct {
	BaseURL       string
	Environment   string
	Timeout       time.Duration
	Retries       int
	Human         bool
	APIKey        string
	APIKeySource  string
	MockStateFile string
	MockStateMode string
	RevealSecret  bool
}

type Backends struct {
	Merchant      apiclient.MerchantClient
	Registration  apiclient.RegistrationClient
	Webhook       apiclient.WebhookClient
	Credentials   apiclient.CredentialsClient
	Store         apiclient.StoreClient
	Product       apiclient.ProductClient
	Plan          apiclient.PlanClient
	Price         apiclient.PriceClient
	PaymentMethod apiclient.PaymentMethodClient
	Checkout      apiclient.CheckoutClient
	Wallet        apiclient.WalletClient
	Event         apiclient.EventClient
	Discovery     apiclient.DiscoveryClient
	Shop          apiclient.ShopClient
}

type mixedMerchantRegisterUpdater struct {
	register sdkbackend.MerchantRegisterer
	update   mockbackend.MerchantAdapter
}

func (m mixedMerchantRegisterUpdater) Register(ctx context.Context, in apiclient.RegisterMerchantInput) (*apiclient.Merchant, apiclient.Meta, error) {
	return m.register.Register(ctx, in)
}

func (m mixedMerchantRegisterUpdater) Update(ctx context.Context, in apiclient.UpdateMerchantInput) (*apiclient.Merchant, apiclient.Meta, error) {
	return m.update.Update(ctx, in)
}

type App struct {
	Cfg      GlobalConfig
	Backends Backends
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
}

type flagSet struct {
	human         *bool
	baseURL       *string
	environment   *string
	timeout       *time.Duration
	retries       *int
	apiKeyStdin   *bool
	apiKeyFile    *string
	mockStateFile *string
	revealSecret  *bool
}

func addGlobalFlags(root *cobra.Command) *flagSet {
	fs := &flagSet{}
	fs.human = root.PersistentFlags().Bool("human", false, "print compact human-readable output instead of JSON")
	fs.baseURL = root.PersistentFlags().String("base-url", "", "Plaidly API base URL (default https://api.plaidly.io, env PLAIDLY_BASE_URL)")
	fs.environment = root.PersistentFlags().String("environment", "sandbox", "sandbox or production (informational, gates sandbox-only guardrails)")
	fs.timeout = root.PersistentFlags().Duration("timeout", 15*time.Second, "context deadline applied to the whole command invocation")
	fs.retries = root.PersistentFlags().Int("retries", 2, "retry count for idempotent/safe operations (GETs and mutating calls carrying an idempotency key)")
	fs.apiKeyStdin = root.PersistentFlags().Bool("api-key-stdin", false, "read the API key as a single trimmed line from stdin")
	fs.apiKeyFile = root.PersistentFlags().String("api-key-file", "", "read the API key from a file (must not be group/other readable)")
	fs.mockStateFile = root.PersistentFlags().String("mock-state-file", "", "persist mock backend state to this JSON file (default: in-memory only, resets every invocation)")
	fs.revealSecret = root.PersistentFlags().Bool("reveal-secret", false, "allow printing a one-time secret to an interactive terminal")
	return fs
}

func newHTTPClient() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func buildApp(cmd *cobra.Command, app *App, fs *flagSet) error {
	cfg := GlobalConfig{
		Human:        *fs.human,
		Environment:  *fs.environment,
		Timeout:      *fs.timeout,
		Retries:      *fs.retries,
		RevealSecret: *fs.revealSecret,
	}

	cfg.BaseURL = *fs.baseURL
	if cfg.BaseURL == "" {
		cfg.BaseURL = os.Getenv("PLAIDLY_BASE_URL")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}

	key, source, secErr := secretsrc.Resolve(secretsrc.Options{
		Stdin:     app.Stdin,
		StdinFlag: *fs.apiKeyStdin,
		FilePath:  *fs.apiKeyFile,
		EnvValue:  os.Getenv("PLAIDLY_API_KEY"),
	})
	if secErr != nil {
		return secErr
	}
	cfg.APIKey = key
	cfg.APIKeySource = source

	cfg.MockStateFile, cfg.MockStateMode = resolveMockStateFile(*fs.mockStateFile)

	app.Cfg = cfg

	var sdkClient *plaidly.Client
	if cfg.APIKey != "" {
		client, err := plaidly.NewClient(cfg.APIKey,
			plaidly.WithBaseURL(cfg.BaseURL),
			plaidly.WithHTTPClient(newHTTPClient()),
		)
		if err != nil {
			return apierror.Internal("failed to construct API client: " + err.Error())
		}
		sdkClient = client
	}

	mockState, err := mockbackend.New(cfg.MockStateFile)
	if err != nil {
		return apierror.Internal("failed to load mock state: " + err.Error())
	}

	doer := sdkbackend.Doer{Retries: cfg.Retries}

	regClient := sdkClient
	if regClient == nil {
		client, err := plaidly.NewClient(bootstrapAPIKeyPlaceholder,
			plaidly.WithBaseURL(cfg.BaseURL),
			plaidly.WithHTTPClient(newHTTPClient()),
		)
		if err != nil {
			return apierror.Internal("failed to construct registration bootstrap client: " + err.Error())
		}
		regClient = client
	}

	backends := Backends{
		Event:        sdkbackend.NewEventVerifier(),
		Discovery:    mockbackend.NewDiscoveryAdapter(mockState, cfg.BaseURL),
		Registration: sdkbackend.NewRegistrationClient(regClient, doer),
		Shop:         shopbackend.New(cfg.BaseURL, cfg.APIKey, newHTTPClient(), doer),
	}

	merchantRU := mixedMerchantRegisterUpdater{
		register: sdkbackend.NewMerchantRegisterer(regClient, doer),
		update:   mockbackend.NewMerchantAdapter(mockState),
	}

	if sdkClient != nil {
		backends.Merchant = apiclient.ComposeMerchant(sdkbackend.NewMerchantGetter(sdkClient, doer), merchantRU)
		backends.PaymentMethod = apiclient.ComposePaymentMethod(sdkbackend.NewPaymentMethodLister(sdkClient, doer), sdkbackend.NewPaymentMethodPolicyUpdater(sdkClient, doer))
		backends.Checkout = apiclient.ComposeCheckout(sdkbackend.NewCheckoutCreateGetter(sdkClient, doer), sdkbackend.NewCheckoutSelecter(sdkClient, doer))
		backends.Wallet = sdkbackend.NewWalletBackend(sdkClient, doer)
		backends.Store = sdkbackend.NewStoreBackend(sdkClient, doer)
		backends.Product = sdkbackend.NewCatalogItemBackend(sdkClient, doer, "product")
		backends.Plan = sdkbackend.NewCatalogItemBackend(sdkClient, doer, "plan")
		backends.Price = sdkbackend.NewPriceBackend(sdkClient, doer)
		backends.Webhook = sdkbackend.NewWebhookBackend(sdkClient, doer)
		backends.Credentials = sdkbackend.NewCredentialsBackend(sdkClient, doer)
	} else {
		backends.Merchant = apiclient.ComposeMerchant(unauthenticatedMerchantGetter{}, merchantRU)
		backends.PaymentMethod = apiclient.ComposePaymentMethod(unauthenticatedPaymentMethodLister{}, unauthenticatedPaymentMethodPolicyUpdater{})
		backends.Checkout = apiclient.ComposeCheckout(unauthenticatedCheckoutCreateGetter{}, unauthenticatedCheckoutSelecter{})
		backends.Wallet = unauthenticatedWalletBackend{}
		backends.Store = mockbackend.NewStoreAdapter(mockState)
		backends.Product = mockbackend.NewProductAdapter(mockState)
		backends.Plan = mockbackend.NewPlanAdapter(mockState)
		backends.Price = mockbackend.NewPriceAdapter(mockState)
		backends.Webhook = unauthenticatedWebhookBackend{}
		backends.Credentials = unauthenticatedCredentialsBackend{}
	}

	app.Backends = backends
	return nil
}

func resolveMockStateFile(flagValue string) (string, string) {
	if flagValue != "" {
		return flagValue, "flag"
	}
	env := os.Getenv("PLAIDLY_CLI_MOCK_STATE")
	if env == "" {
		return "", "in-memory"
	}
	switch strings.ToLower(env) {
	case "1", "true", "yes", "on":
		return defaultMockStatePath(), "env-default-path"
	default:
		return env, "env-path"
	}
}

func defaultMockStatePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".plaidly-cli/mock-state.json"
	}
	return filepath.Join(home, ".plaidly-cli", "mock-state.json")
}
