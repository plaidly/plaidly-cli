# Dependencies: real vs mock, command by command

Backend wiring happens in one place: `internal/cli/app.go` (`buildApp`). To promote a
mock command to real once its API ships, change the relevant line there (and add the
matching `sdkbackend` implementation) — no command-layer (`internal/cli/*.go`) changes
are needed, since commands only depend on the small interfaces in `internal/apiclient`.

As of `plaidly-go` v0.4.0 (BDT-542 registration/PoW, BDT-223 catalog, BDT-529 payment
policy, and the corrected checkout-intent contract) plus the BDT-544 SDK addition
(`GetMerchantCredentialStatus`/`RotateMerchantCredential`/`RevokeMerchantCredential`/
`UpdateMerchantWebhook`/`TestMerchantWebhookDelivery` — see `plaidly-go` PR #5, these
endpoints already existed server-side but had no high-level SDK wrapper), everything
below is real except `merchant update`, which genuinely has no server-side endpoint.
`mockbackend` is now only the fallback path when no API key is configured
(`store`/`product`/`plan`/`price`, matching the pre-existing pattern already used by
`merchant get`/`payment-method list`/`checkout create`/`checkout get`/`wallet`).

| Command | Status | Notes |
|---|---|---|
| `discover` | Local, accurate | Not backed by a network call by design — there is still no dedicated discovery endpoint in plaidly-api, but the document it returns (`base_url`, `auth_scheme`, `environments`, `docs_url`) is genuinely correct static metadata about this CLI's own configuration, not a fabricated fixture. Left unconditional (`mockbackend.NewDiscoveryAdapter`, unaffected by API key presence). |
| `merchant register-request-email` | REAL, unconditional | `RequestEmailVerification` → `POST /v1/merchants/email-verification`. Step 1 of BDT-542 sandbox registration. `security: []` in the OpenAPI spec — works with **no API key configured**, since a fresh merchant doesn't have one yet. Wired via a small always-constructed "registration bootstrap" SDK client (`internal/cli/app.go`, `regClient`) that uses a placeholder API key value the endpoint ignores. |
| `merchant register-confirm-email` | REAL, unconditional | `ConfirmEmailVerification` → `POST /v1/merchants/email-verification/confirm`. Step 2. Same unconditional wiring as above. |
| `merchant register` | REAL, unconditional | Step 3. Orchestrates the whole proof-of-work leg internally (see "Registration flow" in `README.md`): calls `RequestRegistrationProofOfWork`, and if `required` is true, solves it locally with `plaidly.SolveProofOfWork` before calling `RegisterMerchant` with the solved `proof_of_work_challenge_id`/`proof_of_work_nonce`. Requires `--registration-intent-id` from the two steps above; omitting it returns a descriptive `VALIDATION_ERROR` (not a generic usage error) explaining the workflow. Implemented in `internal/sdkbackend/merchant.go` (`MerchantRegisterer`). |
| `merchant get` | REAL | `GetMe` → `GET /v1/me`. `internal/sdkbackend/merchant.go`'s `convertMerchant` still deliberately never copies `ApiKey`/`WebhookSecret` into the output on `get` (only `register` returns them, matching real one-time-secret semantics). `environment` is now populated from the wire `sandbox` boolean when present (`sandbox: true` → `"sandbox"`, `false` → `"production"`); `status`/`updated_at` still aren't part of the real `Merchant` shape and render empty. |
| `merchant update` | MOCK | **No real endpoint, and there genuinely isn't one to add.** The live API has no PATCH/PUT for a merchant's `name`/`email` — only `PUT /v1/me/webhook` exists (a distinct resource; see `webhook configure` below). Composited in `internal/cli/app.go` via `mixedMerchantRegisterUpdater`: `Register` is real, `Update` stays on `mockbackend.MerchantAdapter`. |
| `shop guide`, `shop tools`, `shop call` | REAL, unconditional | `POST /mcp` (`initialize`, `tools/list`, `tools/call`) through `internal/shopbackend`, plain `net/http`, no SDK. Merchant tools need an API key; the server says so. Test network only. |
| `webhook configure` | REAL when authenticated; AUTH_ERROR otherwise | `UpdateMerchantWebhook` → `PUT /v1/me/webhook` (BDT-544 SDK addition). `internal/sdkbackend/webhook.go` (`WebhookBackend`). Response is the full `Merchant`; `WebhookConfig.UpdatedAt` is stamped client-side (the real `Merchant` shape has no `updated_at`), everything else (`merchant_id`, `url`) comes from the wire response. No mock fallback (matches `checkout select`/`payment-method policy-update`). |
| `webhook test` | REAL when authenticated; AUTH_ERROR otherwise | `TestMerchantWebhookDelivery` → `POST /v1/me/webhook/test` (BDT-544 SDK addition). Same backend as above. `WebhookTestResult.AttemptedAt` is also stamped client-side (the real `WebhookTestDeliveryResult` has no timestamp field). |
| `credentials rotate` | REAL when authenticated; AUTH_ERROR otherwise | `RotateMerchantCredential` → `POST /v1/me/credentials/rotate` (BDT-544 SDK addition). `internal/sdkbackend/credentials.go` (`CredentialsBackend`). `--type` is validated client-side in `internal/cli/credentials.go` (`api_key` or `webhook_secret`) before any network call, so `VALIDATION_ERROR` fires even with no API key configured. Returns the fresh secret from the response `Merchant.ApiKey`/`WebhookSecret` field (response-only, one-time) gated by the existing `execSecretCmd` TTY guard. |
| `credentials revoke` | REAL when authenticated; AUTH_ERROR otherwise | `RevokeMerchantCredential` → `POST /v1/me/credentials/revoke`. Same backend. **`--id` was replaced with `--type`**: the real API has no arbitrary credential IDs, only two fixed slots (`api_key`, `webhook_secret`) addressed by type — revoking ends the previous credential's rotation-overlap grace period early. After revoking, re-fetches `GetMerchantCredentialStatus` to return the current state of that slot. |
| `credentials list` | REAL when authenticated; AUTH_ERROR otherwise | `GetMerchantCredentialStatus` → `GET /v1/me/credentials`. The real API has no enumerable credential history — this endpoint returns one status object for the merchant's two fixed slots, so `list` synthesizes a two-element array (`api_key`, `webhook_secret`) from it: masked previews, `configured`, `created_at`/`last_rotated_at`, and `previous_expires_at` (rotation-overlap grace period) when present. Never includes a usable secret value. |
| `store create/get/update/delete/list` | REAL when an API key is configured; MOCK fallback otherwise | `internal/sdkbackend/catalog.go` (`StoreBackend`) against `POST/GET/PATCH/DELETE /v1/stores(/{id})`. **Real fields:** `name`, `slug`, `description`, `metadata`. `slug` is auto-derived from `--name` (lowercased, non-alphanumerics collapsed to `-`) when `--slug` is omitted. **`--display-name`/`--return-url`/`--locale`/`--branding` have no real API counterpart** (BDT-223's `CatalogStore` doesn't model them) — they are accepted by the mock backend only and silently ignored by the real backend; each flag's `--help` text says so. Falls back to `mockbackend.NewStoreAdapter` when no API key is configured (preserves the existing local-demo/offline workflow, matching the `merchant`/`checkout`/`wallet` unauthenticated-stub precedent but with a full mock CRUD store instead of an auth error, since that's what the original scaffold already relied on for `store`/`product`/`plan`/`price`). |
| `product create/get/update/delete/list/publish/archive` | REAL when authenticated; MOCK fallback otherwise | `CatalogItemBackend` (kind=`product`) against `/v1/products*`. `--store-id` is the owning store id (matches its name here). `--fulfillment-type` is real; `--description` real. |
| `plan create/get/update/delete/list/publish/archive` | REAL when authenticated; MOCK fallback otherwise | `CatalogItemBackend` (kind=`plan`) against `/v1/plans*`. **`--store-id` is actually the owning PRODUCT id for `plan` commands** (a plan's real parent is a product, not a store — BDT-223 has no store-scoped plan filter) — this reuses the CLI's existing generic `catalogClient`/`--store-id` flag shared verbatim between `product` and `plan` (see `internal/cli/catalog.go`); `--help` on every `plan` subcommand says so explicitly. `--description`/`--fulfillment-type` have no real `CatalogPlan` field and are silently ignored (mock-only). |
| `price create/get/update/delete/list/publish/archive` | REAL when authenticated; MOCK fallback otherwise | `PriceBackend` against `/v1/prices*`. **`--product-id` is the owning PLAN id** for the real backend (prices belong to plans, not products — same generic-flag-reuse note as `plan` above). **`--amount` is the integer amount in the token's smallest subunit** for the real backend (e.g. `1000000` for 1.00 USDC at 6 decimals), not a decimal amount — the real `amount_subunits` wire field is an opaque integer string and this CLI does not maintain a per-token decimals table to convert it. `--asset-chain`/`--asset-token`/`--asset-network` map to `allowed_payment_methods` (`chain:network:token` identity strings). `--duration`/`--availability` have no real field (mock-only); real `availability` is instead derived on read from the wire `sandbox` boolean. |
| `payment-method list` | REAL | `ListPaymentMethods` → `GET /v1/payment_methods`. Unchanged. |
| `payment-method policy-update` | REAL when authenticated; AUTH_ERROR otherwise | `UpdatePaymentMethodPolicy` → `PUT /v1/me/payment_method_policy` (BDT-529). `internal/sdkbackend/paymentmethod.go` (`PaymentMethodPolicyUpdater`). The real request only has an `enabled` list (identities not listed are implicitly disabled) — `--disable-*` flags are accepted for backward-compat CLI shape but have no effect against the real backend (everything not in `--enable-*` is already disabled). Output `enabled`/`disabled` are reconstructed from the response's per-identity `entries[].enabled`. No API key → `AUTH_ERROR` (matches `checkout select` below; no mock fallback, since this never had one historically). |
| `checkout create` | REAL | `CreatePaymentSession` → `POST /v1/payment_sessions`. **Wire shape changed in plaidly-go v0.4.0**: the raw generated method now takes `(ctx, *CreatePaymentSessionParams, body)` instead of `(ctx, body, reqEditors...)`, and `CreatePaymentSessionParams.IdempotencyKey` replaces the old manual `RequestEditorFn` header injection. `PaymentMethod` on the request body is now `*PaymentMethod` (pointer, since it's mutually exclusive with the new plural `PaymentMethods` multi-method-checkout-intent field — not wired here, single-method create only). |
| `checkout get` | REAL | `GetPaymentSession` → `GET /v1/payment_sessions/{id}`. Unchanged. |
| `checkout select` | REAL when authenticated; AUTH_ERROR otherwise | `SelectPaymentMethod` → `POST /v1/payment_sessions/{id}/select_method` (the corrected BDT-528 contract — there never was a `/v1/checkout_intents` resource). `internal/sdkbackend/checkout.go` (`CheckoutSelecter`). No API key → `AUTH_ERROR` (no mock fallback; matches `checkout create`/`get`). |
| `wallet list` | REAL | `ListWallets` → `GET /v1/wallets`. Unchanged. |
| `wallet get` | REAL | `GetWallet` → `GET /v1/wallets/{id}`. Unchanged. |
| `event verify` | REAL | Wraps `plaidly.VerifyWebhookAny` (pure local HMAC verification, no network call). Unchanged. |
| `config export` | REAL | Local-only, no network call. Unchanged. |

## Registration bootstrap client has no API-key gate

`internal/cli/app.go`'s `buildApp` always constructs a `regClient` (`*plaidly.Client`):
it reuses the real authenticated `sdkClient` when one exists, and otherwise builds a
throwaway client with a placeholder API-key string purely to satisfy
`plaidly.NewClient`'s non-empty-key precondition. This is safe because all four
registration endpoints (`POST /v1/merchants/email-verification`, `.../confirm`,
`POST /v1/merchants/registration-proof-of-work`, `POST /v1/merchants`) are declared
`security: []` in the OpenAPI spec — the server does not look at `X-API-Key` for them at
all. This lets `merchant register-request-email`/`register-confirm-email`/`register` work
from a completely cold start, which is the entire point of the flow: an agent has no key
yet when it starts registering.

## Catalog generic-parent-id flag reuse (`--store-id` / `--product-id`)

`internal/cli/catalog.go`'s `newCatalogCmd` builds `product` and `plan` off one shared
command scaffold with one shared `--store-id` flag, and `internal/cli/price.go` has one
`--product-id` flag shared by `price create`/`update`/`list`. This predates BDT-223
landing and was designed around the mock's flat, kind-discriminated `CatalogItem` model.
The real API has a strict hierarchy (store → product → plan → price) where each level's
parent-id field name differs (`store_id` on products, `product_id` on plans, `plan_id` on
prices). Rather than fork the CLI surface into separate flag names per resource (a larger,
riskier change to already-shipped command names), `internal/sdkbackend/catalog.go` treats
the shared flag value as "the id of this item's real immediate parent" and every affected
`--help` string says so explicitly. This is a pragmatic, documented interpretation, not a
silent behavior change — see the `plan`/`price` rows above.

## Proof-of-work solve is synchronous and non-cancellable

`plaidly.SolveProofOfWork(challenge, difficultyBits)` (in `plaidly-go`) is a plain
incrementing-counter loop with no `context.Context` parameter, so `merchant register`'s
`--timeout` does not preempt it mid-solve — only the surrounding HTTP calls respect the
deadline. For the difficulty levels plaidly-api issues today this resolves in well under
a second; if the server ever issues much higher difficulties, this would need an SDK
change (a cancellable variant) to stay correctly bounded by `--timeout`.

## Idempotency-Key header injection (catalog + checkout create)

`plaidly-go` v0.4.0's generated `Create*` methods (`CreateStore`, `CreateProduct`,
`CreatePlan`, `CreatePrice`, `CreatePaymentSession`) all now take a typed
`*Create*Params{IdempotencyKey *string}` argument that oapi-codegen turns into the
`Idempotency-Key` header — no more manual `RequestEditorFn` closures (the pattern the
v0.3.0-era `checkout create` wiring used, since removed). Every `sdkbackend` create
method passes `nil` params when no idempotency key was supplied, and a populated
`*Params{IdempotencyKey: &key}` otherwise.

## Request-ID response header

Unchanged from the original scaffold: `internal/sdkbackend/doer.go` (`extractMeta`)
checks `X-Request-Id`/`X-Request-ID` first and falls back to a CLI-generated UUIDv4.
No plaidly-api commit has added a response header for this yet as far as this CLI's
tests can tell.

## Mock backend fixture shapes

`internal/mockbackend` is unchanged in spirit — still the pre-BDT-223/542 fixture
shapes described previously — except `Store`/`CatalogItem` now also carry `slug`
(passed straight through from the real-shaped `CreateStoreInput.Slug` /
`CreateCatalogItemInput.Slug` fields so the mock and real code paths share one input
type). `DisplayName`/`ReturnURL`/`Locale`/`Branding`/`Duration`/`Availability` remain
mock-only concepts with no real counterpart, as noted per-command above.
