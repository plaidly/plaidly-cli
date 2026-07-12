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
	ID            string `json:"id"`
	Name          string `json:"name"`
	Email         string `json:"email,omitempty"`
	Environment   string `json:"environment"`
	WebhookURL    string `json:"webhook_url,omitempty"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
	APIKey        string `json:"api_key,omitempty"`
	WebhookSecret string `json:"webhook_secret,omitempty"`
}

type RegisterMerchantInput struct {
	IdempotencyKey       string
	Name                 string
	Email                string
	WebhookURL           string
	Environment          string
	RegistrationIntentID string
}

type RequestEmailVerificationInput struct {
	Email           string
	InvitationToken string
}

type EmailVerificationIntent struct {
	RegistrationIntentID string `json:"registration_intent_id"`
	ExpiresAt            string `json:"expires_at"`
}

type ConfirmEmailVerificationInput struct {
	RegistrationIntentID string
	Code                 string
}

type EmailVerificationConfirmation struct {
	RegistrationIntentID string `json:"registration_intent_id"`
	Verified             bool   `json:"verified"`
}

type UpdateMerchantInput struct {
	IdempotencyKey string
	Name           *string
	Email          *string
	WebhookURL     *string
}

type WebhookConfig struct {
	MerchantID string `json:"merchant_id"`
	URL        string `json:"url"`
	Status     string `json:"status"`
	UpdatedAt  string `json:"updated_at"`
}

type ConfigureWebhookInput struct {
	IdempotencyKey string
	URL            string
}

type WebhookTestResult struct {
	Delivered   bool   `json:"delivered"`
	StatusCode  int    `json:"status_code,omitempty"`
	AttemptedAt string `json:"attempted_at"`
	Message     string `json:"message,omitempty"`
}

type TestWebhookInput struct {
	IdempotencyKey string
}

// Credential describes the live status of one of the merchant's two fixed
// credential slots (api_key or webhook_secret). The real API never exposes a
// usable credential value here -- only a masked preview and timestamps.
type Credential struct {
	Type              string `json:"type"`
	Configured        bool   `json:"configured"`
	Masked            string `json:"masked,omitempty"`
	CreatedAt         string `json:"created_at,omitempty"`
	LastRotatedAt     string `json:"last_rotated_at,omitempty"`
	PreviousExpiresAt string `json:"previous_expires_at,omitempty"`
}

// RotatedCredential is returned exactly once, immediately after a rotation:
// Secret carries the fresh, usable credential value. It is never returned
// again by any other command.
type RotatedCredential struct {
	Type      string `json:"type"`
	Secret    string `json:"secret"`
	RotatedAt string `json:"rotated_at"`
}

type RotateCredentialInput struct {
	IdempotencyKey string
	Type           string
}

type RevokeCredentialInput struct {
	IdempotencyKey string
	Type           string
}

type Store struct {
	ID          string         `json:"id"`
	MerchantID  string         `json:"merchant_id"`
	Name        string         `json:"name"`
	Slug        string         `json:"slug,omitempty"`
	Description string         `json:"description,omitempty"`
	DisplayName string         `json:"display_name,omitempty"`
	Branding    map[string]any `json:"branding,omitempty"`
	ReturnURL   string         `json:"return_url,omitempty"`
	Locale      string         `json:"locale,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
}

type CreateStoreInput struct {
	IdempotencyKey string
	Name           string
	Slug           string
	Description    string
	DisplayName    string
	ReturnURL      string
	Locale         string
	Metadata       map[string]any
	Branding       map[string]any
}

type UpdateStoreInput struct {
	IdempotencyKey string
	ID             string
	Name           *string
	Slug           *string
	Description    *string
	DisplayName    *string
	ReturnURL      *string
	Locale         *string
	Metadata       map[string]any
	Branding       map[string]any
}

type DeleteStoreInput struct {
	IdempotencyKey string
	ID             string
}

type CatalogItem struct {
	ID              string         `json:"id"`
	StoreID         string         `json:"store_id"`
	Kind            string         `json:"kind"`
	Name            string         `json:"name"`
	Slug            string         `json:"slug,omitempty"`
	Description     string         `json:"description,omitempty"`
	FulfillmentType string         `json:"fulfillment_type,omitempty"`
	Status          string         `json:"status"`
	Metadata        map[string]any `json:"metadata,omitempty"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
}

type CreateCatalogItemInput struct {
	IdempotencyKey  string
	StoreID         string
	Name            string
	Slug            string
	Description     string
	FulfillmentType string
	Metadata        map[string]any
}

type UpdateCatalogItemInput struct {
	IdempotencyKey  string
	ID              string
	Name            *string
	Slug            *string
	Description     *string
	FulfillmentType *string
	Metadata        map[string]any
}

type DeleteCatalogItemInput struct {
	IdempotencyKey string
	ID             string
}

type TransitionCatalogItemInput struct {
	IdempotencyKey string
	ID             string
}

type Price struct {
	ID             string  `json:"id"`
	ProductID      string  `json:"product_id"`
	Amount         float64 `json:"amount"`
	Currency       string  `json:"currency"`
	Duration       string  `json:"duration,omitempty"`
	AcceptedAssets []Asset `json:"accepted_assets,omitempty"`
	Availability   string  `json:"availability"`
	Status         string  `json:"status"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

type CreatePriceInput struct {
	IdempotencyKey string
	ProductID      string
	Amount         float64
	Currency       string
	Duration       string
	AcceptedAssets []Asset
	Availability   string
}

type UpdatePriceInput struct {
	IdempotencyKey string
	ID             string
	Amount         *float64
	Currency       *string
	Duration       *string
	AcceptedAssets []Asset
	Availability   *string
}

type DeletePriceInput struct {
	IdempotencyKey string
	ID             string
}

type TransitionPriceInput struct {
	IdempotencyKey string
	ID             string
}

type PaymentMethod struct {
	Chain       string  `json:"chain"`
	Token       string  `json:"token"`
	Network     string  `json:"network"`
	Kind        string  `json:"kind,omitempty"`
	Decimals    int64   `json:"decimals,omitempty"`
	DisplayName string  `json:"display_name,omitempty"`
	MinAmount   float64 `json:"min_amount,omitempty"`
}

type PaymentMethodPolicy struct {
	Enabled   []Asset `json:"enabled,omitempty"`
	Disabled  []Asset `json:"disabled,omitempty"`
	UpdatedAt string  `json:"updated_at,omitempty"`
}

type UpdatePaymentMethodPolicyInput struct {
	IdempotencyKey string
	Enabled        []Asset
	Disabled       []Asset
}

type Checkout struct {
	ID             string         `json:"id"`
	MerchantID     string         `json:"merchant_id,omitempty"`
	Address        string         `json:"address,omitempty"`
	Status         string         `json:"status"`
	ExpectedAmount float64        `json:"expected_amount"`
	Currency       string         `json:"currency,omitempty"`
	PaymentMethod  Asset          `json:"payment_method"`
	Metadata       map[string]any `json:"metadata,omitempty"`
	CreatedAt      string         `json:"created_at"`
	ExpiresAt      string         `json:"expires_at,omitempty"`
	CompletedAt    string         `json:"completed_at,omitempty"`
	Demo           bool           `json:"demo"`
}

type CreateCheckoutInput struct {
	IdempotencyKey string
	Amount         float64
	ExpiresIn      string
	PaymentMethod  Asset
	Metadata       map[string]any
}

type SelectCheckoutInput struct {
	IdempotencyKey string
	CheckoutID     string
	PaymentMethod  Asset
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
