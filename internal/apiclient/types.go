package apiclient

type Meta struct {
	RequestID       string
	RequestIDSource string
}

type Asset struct {
	Chain   string `json:"chain"`
	Token   string `json:"token"`
	Network string `json:"network"`
}

type Merchant struct {
	ID                             string `json:"id"`
	Name                           string `json:"name"`
	Sandbox                        bool   `json:"sandbox"`
	Email                          string `json:"email,omitempty"`
	WebhookURL                     string `json:"webhook_url,omitempty"`
	APIKey                         string `json:"api_key,omitempty"`
	WebhookSecret                  string `json:"webhook_secret,omitempty"`
	PreviousAPIKeyExpiresAt        string `json:"previous_api_key_expires_at,omitempty"`
	PreviousWebhookSecretExpiresAt string `json:"previous_webhook_secret_expires_at,omitempty"`
	RateLimitPerMinute             int64  `json:"rate_limit_per_minute,omitempty"`
	CreatedAt                      string `json:"created_at"`
}

// RegisterMerchantInput backs the "finalize" step of registration
// (POST /v1/merchants). Public/sandbox registration requires
// RegistrationIntentID (from RequestEmailVerification, after email
// confirmation and, unless invitation-exempt, proof-of-work) and, unless the
// registration intent carries a valid invitation token, ProofOfWorkChallengeID
// / ProofOfWorkNonce from a solved RequestRegistrationProofOfWork challenge.
type RegisterMerchantInput struct {
	IdempotencyKey         string
	Name                   string
	Sandbox                bool
	WebhookURL             string
	RegistrationIntentID   string
	ProofOfWorkChallengeID string
	ProofOfWorkNonce       string
}

type UpdateMerchantInput struct {
	IdempotencyKey string
	Name           *string
	Email          *string
	WebhookURL     *string
}

// RequestEmailVerificationInput is step 1 of registration: POST
// /v1/merchants/email-verification. No auth. Always returns the same
// response shape regardless of whether the email is trusted, so it never
// leaks trust-policy membership or account existence.
type RequestEmailVerificationInput struct {
	IdempotencyKey  string
	Email           string
	InvitationToken string
}

type EmailVerificationChallenge struct {
	RegistrationIntentID string `json:"registration_intent_id"`
	ExpiresAt            string `json:"expires_at"`
}

// ConfirmEmailVerificationInput is step 2: POST
// /v1/merchants/email-verification/confirm. No auth.
type ConfirmEmailVerificationInput struct {
	IdempotencyKey       string
	RegistrationIntentID string
	Code                 string
}

type EmailVerificationConfirmation struct {
	RegistrationIntentID string `json:"registration_intent_id"`
	Verified             bool   `json:"verified"`
}

// RequestProofOfWorkInput is step 3: POST
// /v1/merchants/registration-proof-of-work. No auth.
type RequestProofOfWorkInput struct {
	IdempotencyKey       string
	RegistrationIntentID string
}

// ProofOfWorkChallenge is the response of step 3. Required is false only
// when the registration intent carries a valid invitation token, in which
// case every other field is absent and proof-of-work is skipped entirely.
type ProofOfWorkChallenge struct {
	Required         bool   `json:"required"`
	ChallengeID      string `json:"challenge_id,omitempty"`
	AlgorithmVersion string `json:"algorithm_version,omitempty"`
	Challenge        string `json:"challenge,omitempty"`
	Difficulty       int64  `json:"difficulty,omitempty"`
	ExpiresAt        string `json:"expires_at,omitempty"`
}

// SolveProofOfWorkInput drives the pure-local, no-network proof-of-work
// solver: find a nonce such that sha256(challenge + ":" + nonce) has at
// least Difficulty leading zero bits, using AlgorithmVersion
// "sha256-leading-zero-bits-v1" (the only algorithm plaidly-api issues
// today). MaxIterations, if zero, defaults to a generous bound.
type SolveProofOfWorkInput struct {
	AlgorithmVersion string
	Challenge        string
	Difficulty       int64
	MaxIterations    int64
}

type ProofOfWorkSolution struct {
	Nonce            string `json:"nonce"`
	AlgorithmVersion string `json:"algorithm_version"`
	Iterations       int64  `json:"iterations"`
	ElapsedMS        int64  `json:"elapsed_ms"`
}

// ConfigureWebhookInput backs PUT /v1/me/webhook, which returns the full
// Merchant object (secrets scrubbed, same as merchant get).
type ConfigureWebhookInput struct {
	IdempotencyKey string
	URL            string
}

// WebhookTestResult backs POST /v1/me/webhook/test.
type WebhookTestResult struct {
	Delivered  bool   `json:"delivered"`
	StatusCode int64  `json:"status_code,omitempty"`
	Message    string `json:"message,omitempty"`
}

type TestWebhookInput struct {
	IdempotencyKey string
}

// CredentialStatus backs GET /v1/me/credentials. Unlike the pre-BDT-542 mock
// (which modeled a list of individually rotatable Credential records), the
// real endpoint returns a single status snapshot for both credential kinds
// at once and never returns a usable secret value.
type CredentialStatus struct {
	APIKeyPrefix                   string `json:"api_key_prefix"`
	APIKeyCreatedAt                string `json:"api_key_created_at,omitempty"`
	APIKeyLastRotatedAt            string `json:"api_key_last_rotated_at,omitempty"`
	PreviousAPIKeyExpiresAt        string `json:"previous_api_key_expires_at,omitempty"`
	WebhookSecretConfigured        bool   `json:"webhook_secret_configured"`
	WebhookSecretMask              string `json:"webhook_secret_mask,omitempty"`
	WebhookSecretLastRotatedAt     string `json:"webhook_secret_last_rotated_at,omitempty"`
	PreviousWebhookSecretExpiresAt string `json:"previous_webhook_secret_expires_at,omitempty"`
	Sandbox                        bool   `json:"sandbox"`
	CreatedAt                      string `json:"created_at"`
}

const (
	CredentialTypeAPIKey        = "api_key"
	CredentialTypeWebhookSecret = "webhook_secret"
)

// RotateCredentialInput/RevokeCredentialInput back POST
// /v1/me/credentials/rotate and /v1/me/credentials/revoke. Both take only a
// credential_type (no per-credential ID — the real API tracks at most one
// current + one overlapping-previous credential per kind) and both return
// the full Merchant object. Rotate's response carries a genuinely new
// one-time secret; revoke's does not (it only ends the previous credential's
// overlap window early), so the CLI only applies secret-reveal-on-TTY
// handling to the rotate response.
type RotateCredentialInput struct {
	IdempotencyKey string
	Type           string
}

type RevokeCredentialInput struct {
	IdempotencyKey string
	Type           string
}

// Store, Product, Plan, and Price are four separate, linked catalog
// resources (Store -> Product -> Plan -> Price), not one discriminated type.
// This corrects the original mock's CatalogItem{Kind: product|plan} design,
// which does not match the real API.

type Store struct {
	ID          string         `json:"id"`
	MerchantID  string         `json:"merchant_id"`
	Sandbox     bool           `json:"sandbox"`
	Name        string         `json:"name"`
	Slug        string         `json:"slug"`
	Description string         `json:"description,omitempty"`
	Status      string         `json:"status"`
	Metadata    map[string]any `json:"metadata"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
	PublishedAt string         `json:"published_at,omitempty"`
	ArchivedAt  string         `json:"archived_at,omitempty"`
}

type CreateStoreInput struct {
	IdempotencyKey string
	Name           string
	Slug           string
	Description    string
	Metadata       map[string]any
}

type UpdateStoreInput struct {
	IdempotencyKey string
	ID             string
	Name           *string
	Slug           *string
	Description    *string
	Metadata       map[string]any
}

type StoreList struct {
	Data       []Store `json:"data"`
	NextCursor string  `json:"next_cursor,omitempty"`
}

type Product struct {
	ID                  string         `json:"id"`
	StoreID             string         `json:"store_id"`
	MerchantID          string         `json:"merchant_id"`
	Sandbox             bool           `json:"sandbox"`
	Name                string         `json:"name"`
	Slug                string         `json:"slug"`
	Description         string         `json:"description,omitempty"`
	FulfillmentType     string         `json:"fulfillment_type"`
	Status              string         `json:"status"`
	Version             int64          `json:"version"`
	SupersedesProductID string         `json:"supersedes_product_id,omitempty"`
	Metadata            map[string]any `json:"metadata"`
	CreatedAt           string         `json:"created_at"`
	UpdatedAt           string         `json:"updated_at"`
	PublishedAt         string         `json:"published_at,omitempty"`
	ArchivedAt          string         `json:"archived_at,omitempty"`
}

// Product fulfillment types, per CreateProductRequest's enum.
const (
	FulfillmentOneTime      = "one_time"
	FulfillmentSubscription = "subscription"
	FulfillmentMetered      = "metered"
	FulfillmentService      = "service"
)

type CreateProductInput struct {
	IdempotencyKey  string
	StoreID         string
	Name            string
	Slug            string
	FulfillmentType string
	Description     string
	Metadata        map[string]any
}

type UpdateProductInput struct {
	IdempotencyKey  string
	ID              string
	Name            *string
	Slug            *string
	FulfillmentType *string
	Description     *string
	Metadata        map[string]any
}

type ProductList struct {
	Data       []Product `json:"data"`
	NextCursor string    `json:"next_cursor,omitempty"`
}

type Plan struct {
	ID               string         `json:"id"`
	ProductID        string         `json:"product_id"`
	MerchantID       string         `json:"merchant_id"`
	Sandbox          bool           `json:"sandbox"`
	Name             string         `json:"name"`
	Slug             string         `json:"slug"`
	Status           string         `json:"status"`
	Version          int64          `json:"version"`
	SupersedesPlanID string         `json:"supersedes_plan_id,omitempty"`
	Entitlement      map[string]any `json:"entitlement,omitempty"`
	Metadata         map[string]any `json:"metadata"`
	CreatedAt        string         `json:"created_at"`
	UpdatedAt        string         `json:"updated_at"`
	PublishedAt      string         `json:"published_at,omitempty"`
	ArchivedAt       string         `json:"archived_at,omitempty"`
}

type CreatePlanInput struct {
	IdempotencyKey string
	ProductID      string
	Name           string
	Slug           string
	Entitlement    map[string]any
	Metadata       map[string]any
}

type UpdatePlanInput struct {
	IdempotencyKey string
	ID             string
	Name           *string
	Slug           *string
	Entitlement    map[string]any
	Metadata       map[string]any
}

type PlanList struct {
	Data       []Plan `json:"data"`
	NextCursor string `json:"next_cursor,omitempty"`
}

// Price.AmountSubunits is a decimal-string integer amount in the smallest
// token/currency subunit, not a float — the real API dropped the old mock's
// invented float64 Amount. Price also has no Duration field; subscription
// cadence is not modeled on Price at all today (it may live in
// Plan.Entitlement metadata, or may simply not exist yet server-side) — see
// DEPENDENCIES.md.
type Price struct {
	ID                    string         `json:"id"`
	PlanID                string         `json:"plan_id"`
	MerchantID            string         `json:"merchant_id"`
	Sandbox               bool           `json:"sandbox"`
	AmountSubunits        string         `json:"amount_subunits"`
	CurrencyOrToken       string         `json:"currency_or_token"`
	Status                string         `json:"status"`
	Version               int64          `json:"version"`
	SupersedesPriceID     string         `json:"supersedes_price_id,omitempty"`
	AllowedPaymentMethods []string       `json:"allowed_payment_methods,omitempty"`
	Metadata              map[string]any `json:"metadata"`
	CreatedAt             string         `json:"created_at"`
	UpdatedAt             string         `json:"updated_at"`
	PublishedAt           string         `json:"published_at,omitempty"`
	ArchivedAt            string         `json:"archived_at,omitempty"`
}

type CreatePriceInput struct {
	IdempotencyKey        string
	PlanID                string
	AmountSubunits        string
	CurrencyOrToken       string
	AllowedPaymentMethods []string
	Metadata              map[string]any
}

type UpdatePriceInput struct {
	IdempotencyKey           string
	ID                       string
	AmountSubunits           *string
	CurrencyOrToken          *string
	AllowedPaymentMethods    []string
	AllowedPaymentMethodsSet bool
	Metadata                 map[string]any
}

type PriceList struct {
	Data       []Price `json:"data"`
	NextCursor string  `json:"next_cursor,omitempty"`
}

// CatalogListInput is shared by Store/Product/Plan/Price List calls:
// GET /v1/{resource}?status=&cursor=&limit=.
type CatalogListInput struct {
	Status string
	Cursor string
	Limit  int64
}

// ResourceIDInput is shared by Delete/Publish/Archive across all four
// catalog resources, which are wire-identical modulo the path.
type ResourceIDInput struct {
	IdempotencyKey string
	ID             string
}

// CatalogDiscoveryProduct/Plan mirror the buyer-agent discovery endpoints
// (GET /v1/catalog/products[...]), which nest published plans and prices
// inline so a buyer agent needs only one round trip.
type CatalogDiscoveryPlan struct {
	ID          string         `json:"id"`
	ProductID   string         `json:"product_id"`
	MerchantID  string         `json:"merchant_id"`
	Sandbox     bool           `json:"sandbox"`
	Name        string         `json:"name"`
	Slug        string         `json:"slug"`
	Status      string         `json:"status"`
	Version     int64          `json:"version"`
	Entitlement map[string]any `json:"entitlement,omitempty"`
	Metadata    map[string]any `json:"metadata"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
	PublishedAt string         `json:"published_at,omitempty"`
	Prices      []Price        `json:"prices"`
}

type CatalogDiscoveryProduct struct {
	ID              string                 `json:"id"`
	StoreID         string                 `json:"store_id"`
	MerchantID      string                 `json:"merchant_id"`
	Sandbox         bool                   `json:"sandbox"`
	Name            string                 `json:"name"`
	Slug            string                 `json:"slug"`
	Description     string                 `json:"description,omitempty"`
	FulfillmentType string                 `json:"fulfillment_type"`
	Status          string                 `json:"status"`
	Version         int64                  `json:"version"`
	Metadata        map[string]any         `json:"metadata"`
	CreatedAt       string                 `json:"created_at"`
	UpdatedAt       string                 `json:"updated_at"`
	PublishedAt     string                 `json:"published_at,omitempty"`
	Plans           []CatalogDiscoveryPlan `json:"plans"`
}

type CatalogProductList struct {
	Data       []CatalogDiscoveryProduct `json:"data"`
	NextCursor string                    `json:"next_cursor,omitempty"`
}

type ListCatalogProductsInput struct {
	MerchantID string
	Sandbox    bool
	Query      string
	Cursor     string
	Limit      int64
}

// CatalogCheckoutIntent is the result of resolving a published price for
// checkout (POST /v1/catalog/prices/{price_id}/checkout-intent). A buyer
// agent uses these fields to build a checkout create call, placing
// CheckoutReferenceID into that request's metadata.
type CatalogCheckoutIntent struct {
	CheckoutReferenceID   string   `json:"checkout_reference_id"`
	PriceID               string   `json:"price_id"`
	PlanID                string   `json:"plan_id"`
	ProductID             string   `json:"product_id"`
	StoreID               string   `json:"store_id"`
	MerchantID            string   `json:"merchant_id"`
	AmountSubunits        string   `json:"amount_subunits"`
	CurrencyOrToken       string   `json:"currency_or_token"`
	ExpiresAt             string   `json:"expires_at"`
	AllowedPaymentMethods []string `json:"allowed_payment_methods,omitempty"`
}

// PaymentMethod (real name from plaidly's payment_methods catalog) is
// unrelated to checkout method selection below.
type PaymentMethod struct {
	Chain       string  `json:"chain"`
	Token       string  `json:"token"`
	Network     string  `json:"network"`
	Kind        string  `json:"kind,omitempty"`
	Decimals    int64   `json:"decimals,omitempty"`
	DisplayName string  `json:"display_name,omitempty"`
	MinAmount   float64 `json:"min_amount,omitempty"`
}

// PaymentMethodPolicyIdentity/Entry/State back GET+PUT
// /v1/me/payment_method_policy.
type PaymentMethodPolicyIdentity struct {
	Chain   string `json:"chain"`
	Network string `json:"network"`
	Token   string `json:"token"`
}

type PaymentMethodPolicyEntry struct {
	Chain             string `json:"chain"`
	Network           string `json:"network"`
	Token             string `json:"token"`
	Kind              string `json:"kind"`
	Contract          string `json:"contract,omitempty"`
	Decimals          int64  `json:"decimals,omitempty"`
	Enabled           bool   `json:"enabled"`
	Eligible          bool   `json:"eligible"`
	EligibilityReason string `json:"eligibility_reason,omitempty"`
	Effective         bool   `json:"effective"`
}

type PaymentMethodPolicyState struct {
	Version     int64                      `json:"version"`
	Environment string                     `json:"environment"`
	UpdatedAt   string                     `json:"updated_at,omitempty"`
	Entries     []PaymentMethodPolicyEntry `json:"entries"`
}

// UpdatePaymentMethodPolicyInput replaces the merchant's FULL desired set of
// enabled identities; anything not listed is disabled, and an empty slice
// disables every method. There is no separate "disabled" list in the real
// API (the old mock invented additive enable/disable lists).
type UpdatePaymentMethodPolicyInput struct {
	IdempotencyKey string
	Enabled        []PaymentMethodPolicyIdentity
}

// CheckoutMethod is a chain/token/network identity plus the methodID
// discriminator (0 = crypto, 1 = fiat) the real payment-session API
// requires. It intentionally does not reuse Asset (used for policy/price
// identities, which carry no methodID).
type CheckoutMethod struct {
	MethodID int64  `json:"methodID"`
	Chain    string `json:"chain"`
	Token    string `json:"token"`
	Network  string `json:"network"`
}

const (
	CheckoutMethodIDCrypto = 0
	CheckoutMethodIDFiat   = 1
)

type Checkout struct {
	ID             string         `json:"id"`
	MerchantID     string         `json:"merchant_id,omitempty"`
	Address        string         `json:"address,omitempty"`
	Status         string         `json:"status"`
	ExpectedAmount float64        `json:"expected_amount"`
	Currency       string         `json:"currency,omitempty"`
	PaymentMethod  CheckoutMethod `json:"payment_method"`
	PaymentURL     string         `json:"payment_url,omitempty"`
	ExplorerURL    string         `json:"explorer_url,omitempty"`
	QRData         string         `json:"qr_data,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
	CreatedAt      string         `json:"created_at"`
	ExpiresAt      string         `json:"expires_at,omitempty"`
	CompletedAt    string         `json:"completed_at,omitempty"`
	Demo           bool           `json:"demo"`
	Simulated      bool           `json:"simulated,omitempty"`
}

// CreateCheckoutInput accepts exactly one of PaymentMethod (legacy: a single,
// immediately bound method) or PaymentMethods (a candidate set of up to 20;
// the server intersects it with merchant policy and currently-enabled rails
// and returns a checkout intent for the payer to select from via
// checkout select). Supplying both, or neither, is a usage error mirroring
// the API's own 400.
type CreateCheckoutInput struct {
	IdempotencyKey string
	Amount         float64
	ExpiresIn      string
	PaymentMethod  *CheckoutMethod
	PaymentMethods []CheckoutMethod
	Metadata       map[string]any
}

// SelectCheckoutInput backs POST
// /v1/payment_sessions/{session_id}/select_method. CheckoutID here is the
// intent id returned when checkout create was called with a candidate set.
// No auth required — the payer authorizes with knowledge of the intent id.
type SelectCheckoutInput struct {
	IdempotencyKey string
	CheckoutID     string
	PaymentMethod  CheckoutMethod
}

type Event struct {
	EventType string  `json:"event_type"`
	SessionID string  `json:"session_id"`
	Status    string  `json:"status"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Chain     string  `json:"chain"`
	Network   string  `json:"network"`
	Timestamp string  `json:"timestamp"`
}

type VerifyEventInput struct {
	Payload          []byte
	Signature        string
	Secrets          []string
	ToleranceSeconds int
}

type Wallet struct {
	ID                string `json:"id"`
	Address           string `json:"address"`
	Network           string `json:"network"`
	Type              string `json:"type"`
	AssignedSessionID string `json:"assigned_session_id,omitempty"`
	CreatedAt         string `json:"created_at"`
}

type DiscoveryDocument struct {
	OpenAPIURL   string   `json:"openapi_url"`
	BaseURL      string   `json:"base_url"`
	AuthScheme   string   `json:"auth_scheme"`
	Environments []string `json:"environments"`
	DocsURL      string   `json:"docs_url"`
}

type ResolvedConfig struct {
	BaseURL          string `json:"base_url"`
	Environment      string `json:"environment"`
	Timeout          string `json:"timeout"`
	Retries          int    `json:"retries"`
	Human            bool   `json:"human"`
	APIKeySource     string `json:"api_key_source,omitempty"`
	APIKeyConfigured bool   `json:"api_key_configured"`
	MockStateFile    string `json:"mock_state_file,omitempty"`
	MockStateMode    string `json:"mock_state_mode"`
}
