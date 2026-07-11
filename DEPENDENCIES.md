# Dependencies: real vs mock, command by command

Backend wiring happens in one place: `internal/cli/app.go` (`buildApp`). To promote a
mock command to real once its API ships, change the relevant line there (and add the
matching `sdkbackend` implementation) — no command-layer (`internal/cli/*.go`) changes
are needed, since commands only depend on the small interfaces in `internal/apiclient`.

| Command | Status | Notes |
|---|---|---|
| `discover` | MOCK | No stable discovery endpoint exists in plaidly-api today. Returns a canned document (`openapi_url`, `base_url`, `auth_scheme`, `environments`, `docs_url`). **Real endpoint needed:** a `GET /.well-known/plaidly` or `GET /v1/discovery` (or similar) serving this shape — not scoped to BDT-542/BDT-223, needs its own ticket. |
| `merchant register` | MOCK | Current `plaidly-go` `Client.RegisterMerchant` / `POST /v1/merchants` is the OLD shape and is about to be redesigned by **BDT-542** (idempotent sandbox registration, one-time secret return, richer `Merchant` fields). Intentionally not wired to avoid building against a contract that's about to change. **Unblocked by:** BDT-542. |
| `merchant get` | REAL | `GetMe` → `GET /v1/me`. Stable today. **Caveat:** the current `plaidlyapi.Merchant` struct's wire format includes a non-optional `api_key` field (and an optional `webhook_secret`) even on plain reads — this looks like a pre-existing minor secret-exposure quirk in the live API, not something introduced by this CLI. `internal/sdkbackend/merchant.go`'s `convertMerchant` deliberately does **not** copy `ApiKey`/`WebhookSecret` into the CLI's output, so `merchant get` never surfaces a secret even though the SDK struct currently carries one. `environment`, `status`, and `updated_at` are not part of the current `Merchant` shape either, so they render as empty strings until BDT-542 adds them. |
| `merchant update` | MOCK | No update endpoint exists today. **Unblocked by:** BDT-542. |
| `webhook configure` | MOCK | No standalone webhook-configuration endpoint exists (today `webhook_url` is only set at merchant creation). **Unblocked by:** BDT-542. |
| `webhook test` | MOCK | No test-delivery endpoint exists. **Unblocked by:** BDT-542. |
| `credentials rotate` | MOCK | No credential-lifecycle endpoints exist. **Unblocked by:** BDT-542. |
| `credentials revoke` | MOCK | Same as above. **Unblocked by:** BDT-542. |
| `credentials list` | MOCK | Same as above. **Unblocked by:** BDT-542. |
| `store create/get/update/delete/list` | MOCK | Store/catalog resources don't exist server-side yet. **Unblocked by:** BDT-223. |
| `product create/get/update/delete/list/publish/archive` | MOCK | Same. **Unblocked by:** BDT-223. |
| `plan create/get/update/delete/list/publish/archive` | MOCK | Same. **Unblocked by:** BDT-223. |
| `price create/get/update/delete/list/publish/archive` | MOCK | Same. **Unblocked by:** BDT-223. |
| `payment-method list` | REAL | `ListPaymentMethods` → `GET /v1/payment_methods`. Stable today. |
| `payment-method policy-update` | MOCK | No acceptance-policy endpoint exists; today payment methods are a merchant-level config with no CLI/API write path. **Unblocked by:** a policy/config ticket not yet filed (adjacent to BDT-542's "merchant config" surface but not explicitly scoped there — flag this gap when BDT-542 is scoped in detail). |
| `checkout create` | REAL | `CreatePaymentSession` → `POST /v1/payment_sessions`, called via `client.Raw()` (see "Idempotency-Key header injection" below). |
| `checkout get` | REAL | `GetPaymentSession` → `GET /v1/payment_sessions/{id}`, called via `client.Raw()`. |
| `checkout select` | MOCK | No payment-rail-selection endpoint exists; today the payment method is fixed at session creation. **Unblocked by:** not scoped in BDT-542 or BDT-223 — needs its own ticket if agent-driven rail switching on an existing session becomes a real product requirement. |
| `wallet list` | REAL | `ListWallets` → `GET /v1/wallets`. Bonus real command group per the ticket (stable, "wallet/payment-method discovery"). |
| `wallet get` | REAL | `GetWallet` → `GET /v1/wallets/{id}`. |
| `event verify` | REAL | Wraps `plaidly.VerifyWebhookAny` (pure local HMAC verification, no network call). Fully real and stable — it's SDK crypto, not an API endpoint. |
| `config export` | REAL | Local-only: dumps the CLI's own resolved config (base URL, environment, timeout, retries, API key source/presence, mock state mode). No network call, nothing to "unblock." |

## SDK gap #1: Idempotency-Key header injection

**Checked, and it works cleanly — no SDK modification needed.** The generated
`plaidlyapi.Client.CreatePaymentSession(ctx, body, reqEditors ...RequestEditorFn)`
(in `plaidly-go/generated/plaidlyapi/plaidlyapi.gen.go`) already accepts a variadic
`RequestEditorFn` per call, on top of the client-level editors installed by
`plaidly.NewClient`. `internal/sdkbackend/checkout.go` uses `client.Raw()` to call this
generated method directly (bypassing the high-level `plaidly.Client.CreatePaymentSession`
wrapper, which doesn't expose a way to pass per-call editors) and injects
`Idempotency-Key: <key>` via a `RequestEditorFn` closure when an idempotency key is
present. plaidly-api's own convention (confirmed by grep of
`plaidly-api/generated/api/server.gen.go` and `plaidly-api/internal/moneyops/controls.go`)
uses the header name exactly `Idempotency-Key`, merchant-scoped, 24h TTL,
payload-fingerprinted, matching what this CLI sends.

## SDK gap #2: request-id response header

**Checked — no server-side response header is set today; the CLI falls back to a
client-generated UUID, labeled accordingly.** Grepped `plaidly-api/internal/middlewares/`
(`tracing.go`, `logger.go`, `cors.go`, `recovery.go`, `api_key_auth.go`,
`docs_basic_auth.go`, `rate_limit.go`, `context.go`) — the only request-correlation
middleware present is OpenTelemetry span creation (`otelhttp.NewHandler`), which does
not add an `X-Request-Id` (or similar) response header. `plaidly-api/tests/prod_smoke`
defensively checks for `X-Request-Id`, `X-Request-ID`, `X-Correlation-Id`,
`X-Correlation-ID`, `Traceparent`, and `X-Cloud-Trace-Context` on responses, but that's
smoke-test tolerance for whatever a reverse proxy/CDN might add in front of prod, not
evidence that plaidly-api itself sets one.

Given that, `internal/sdkbackend/doer.go` (`extractMeta`) checks the response for
`X-Request-Id` / `X-Request-ID` first (so it "just works" the moment such a header is
added server-side, with zero CLI changes) and falls back to a CLI-generated UUIDv4
when neither header is present, which is the case for every real command today. Every
`apiclient.Meta` carries a `RequestIDSource` field (`"server"` vs `"client"`) internally
for this reason, though the JSON envelope itself only ever exposes the single
`request_id` field per the ticket's contract — scripts should treat `request_id` as an
opaque correlation value regardless of source, not assume it's always server-authoritative.

**Follow-up:** once plaidly-api adds a real request-ID middleware, no CLI code needs to
change beyond confirming the exact header name matches what `extractMeta` already checks.

## Mock backend fixture shapes

Fixture types (`internal/apiclient/types.go`) were designed directly from the BDT-542
and BDT-223 ticket bodies supplied for this work, not invented independently:

- `Merchant`: `id`, `name`, `email`, `environment` (`sandbox`|`production`),
  `webhook_url`, `status`, `created_at`, `updated_at`, plus one-time `api_key` /
  `webhook_secret` fields that are populated **only** on the `register` response (the
  mock backend clears them before storing, so a subsequent `merchant get` would never
  echo them back even once BDT-542 lands and this command is rewired to real).
- `Credential`: `id`, `type` (`api_key`|`webhook_secret`), `created_at`, `rotated_at`,
  `revoked_at` (nullable). `rotate` returns a new one-time secret value; `list` never
  includes secret values.
- `Store`: `id`, `merchant_id`, `name`, `display_name`, `branding` (map), `return_url`,
  `locale`, `metadata` (map), `created_at`, `updated_at`.
- `CatalogItem` (backs both `product` and `plan`): `id`, `store_id`, `kind`
  (`product`|`plan`), `name`, `description`, `fulfillment_type`, `status`
  (`draft`|`published`|`archived`), `metadata`, `created_at`, `updated_at`, with
  `publish`/`archive` transitions (archived items cannot be re-published — mirrors a
  typical catalog lifecycle guard).
- `Price`: `id`, `product_id`, `amount`, `currency`, `duration` (ISO-8601, e.g.
  `P30D`), `accepted_assets` (list of `{chain, token, network}`, mirroring the SDK's
  `PaymentMethod` shape), `availability` (`sandbox`|`production`), `status`,
  `created_at`, `updated_at`.

## Follow-up once BDT-542 / BDT-223 land

1. **BDT-542 lands:**
   - `internal/sdkbackend/merchant.go`: add `Register`/`Update` methods calling the new
     endpoints; in `internal/cli/app.go`, replace `mockbackend.NewMerchantAdapter(...)`
     (currently the `merchantRU` half of `apiclient.ComposeMerchant`) with the new real
     implementation, and drop the composite entirely once `Get` and `Register`/`Update`
     are all real.
   - Add `sdkbackend` implementations for `WebhookClient` and `CredentialsClient`; swap
     `mockbackend.NewWebhookAdapter` / `mockbackend.NewCredentialsAdapter` in
     `app.go`.
   - Re-verify the one-time-secret shape (`api_key`/`webhook_secret` only on register,
     never on get/update) still matches what the mock assumed; adjust
     `internal/apiclient/types.go` if the real field names differ.
2. **BDT-223 lands:**
   - Add `sdkbackend` implementations for `StoreClient`, `ProductClient`, `PlanClient`,
     `PriceClient`; swap the corresponding `mockbackend.New...Adapter` calls in
     `app.go`.
   - Confirm whether the real API models "product" and "plan" as one resource type with
     a discriminator (as this mock assumes, via `CatalogItem.Kind`) or as genuinely
     separate resources/tables; adjust `internal/apiclient/types.go` and
     `internal/sdkbackend` accordingly if not.
3. **Either ticket:** once real endpoints exist, re-check the Idempotency-Key and
   request-ID findings above against the new endpoints specifically — this analysis
   only covers the endpoints that are real today (`GetMe`, `CreatePaymentSession`,
   `GetPaymentSession`, `ListPaymentMethods`, `ListWallets`, `GetWallet`).
