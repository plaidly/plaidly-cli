# plaidly-cli

A non-interactive command-line client for the Plaidly crypto payments API, built for
AI agents and scripts rather than humans typing at a terminal. Every command emits a
single JSON object to stdout and exits with a stable, documented exit code.

Part of Linear epic BDT-541 ("AI-first Plaidly"), ticket BDT-544.

## Architecture

Every resource group (merchant, registration, webhook, credentials, store, product,
plan, price, payment-method, checkout, wallet, event, discovery) is defined as a small
Go interface in [`internal/apiclient`](internal/apiclient). There are two
implementations:

- [`internal/sdkbackend`](internal/sdkbackend) wraps the official
  [`plaidly-go`](https://github.com/plaidly/plaidly-go) SDK (`v0.4.0+`, plus the BDT-544
  credential/webhook-management additions) for endpoints that are real and stable today —
  as of BDT-542 (registration/proof-of-work), BDT-223 (catalog), BDT-529 (payment-method
  policy), and BDT-544 (credential rotation/revocation, webhook management) landing,
  that's everything except `merchant update` (genuinely no server-side endpoint).
- [`internal/mockbackend`](internal/mockbackend) is an in-memory (optionally
  file-persisted) fixture store. It now backs only: (a) `merchant update`, the one
  resource with genuinely no real endpoint, and (b) `store`/`product`/`plan`/`price` when
  **no API key is configured**, as a local/offline-dev fallback (an agent can still run a
  full catalog demo without hitting the network or holding a key).

Command construction happens once, in [`internal/cli/app.go`](internal/cli/app.go)
(`buildApp`), which wires each interface field on the `Backends` struct to either a
`sdkbackend` or `mockbackend` implementation (or, for groups that mix real and mock
methods, a small composite from [`internal/apiclient/compose.go`](internal/apiclient/compose.go),
e.g. `merchant register` is real while `merchant update` stays mock). Nothing in
`internal/cli/*.go` (the cobra command layer) needs to change to promote a command from
mock to real, since commands only ever depend on the small interfaces. See
[`DEPENDENCIES.md`](DEPENDENCIES.md) for the full command-by-command real/mock
breakdown, including the couple of flags whose real-backend semantics differ from the
mock (documented per-flag in `--help` text too).

## Install

```bash
go install github.com/plaidly/plaidly-cli/cmd/plaidly-cli@latest
```

This will not work until `github.com/plaidly/plaidly-cli` exists as a real, pushed
GitHub repository — this scaffold is currently local-only (see "Repo status" below).
Until then, build from source:

```bash
git clone <this-repo>
cd plaidly-cli
go build -o plaidly-cli ./cmd/plaidly-cli
```

## Repo status

This directory is a local git repository with no remote configured. It was scaffolded
at `src/plaidly/plaidly-sdks/plaidly-cli/` under the module path
`github.com/plaidly/plaidly-cli`, matching where the real repo will live once a human
runs `gh repo create plaidly/plaidly-cli` and pushes it. The module path will keep
working unchanged after that point.

## JSON by default

Every command prints exactly one JSON object to stdout on success:

```json
{
  "request_id": "...",
  "idempotency_key": "...",
  "data": { }
}
```

`idempotency_key` is only present for mutating commands. `data` may be an object or an
array depending on the command (e.g. `store list` returns an array).

Pass `--human` to switch to a compact, greppable line-oriented format instead
(`key=value`, one resource per line for lists). JSON is the default and `--human` is
opt-in — not the other way around — because this CLI's primary caller is an agent or
script, not a human at a terminal.

Errors are also a single JSON object on stdout, shaped:

```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "...",
    "http_status": 404,
    "request_id": "..."
  }
}
```

This keeps stdout parseable in both the success and failure case — a script never has
to guess whether a given line of stdout is data or an error, and never gets a mix of
human prose and JSON on the same stream. A short human-readable message is additionally
written to stderr for anyone watching the terminal.

## Exit codes

| Code | Meaning | `error.code` |
|------|---------|---------------|
| 0 | success | — |
| 1 | generic / unexpected error | `INTERNAL_ERROR` |
| 2 | usage error (bad flags/args; cobra's own usage errors land here too) | `USAGE_ERROR` |
| 3 | auth error (missing/invalid API key, 401/403 from the API) | `AUTH_ERROR` |
| 4 | not found (404) | `NOT_FOUND` |
| 5 | conflict / idempotency-key payload mismatch (409) | `CONFLICT` |
| 6 | rate limited (429) | `RATE_LIMITED` |
| 7 | validation error (422, or structured field errors) | `VALIDATION_ERROR` |
| 8 | timeout (context deadline exceeded / network timeout) | `TIMEOUT` |
| 130 | interrupted (SIGINT/SIGTERM caught mid-request) | `INTERRUPTED` |

Implemented in [`internal/exitcode`](internal/exitcode/exitcode.go) and
[`internal/apierror`](internal/apierror/apierror.go).

## Secret handling

Three ways to supply the API key, in this precedence order (highest first):

1. `--api-key-file <path>` — reads the key from a file. The file's permission bits are
   checked first (`os.Stat`); if group or other has any read bit set
   (`mode & 0077 != 0`), the CLI refuses with a usage error (exit 2) rather than reading
   it. This check is Unix-only; on non-Unix platforms it is skipped (no equivalent ACL
   check is implemented — treat file permissions as advisory on Windows).
2. `--api-key-stdin` — reads a single line from stdin, trimmed.
3. `PLAIDLY_API_KEY` environment variable.

There is deliberately **no `--api-key <value>` flag**. A key passed as a literal CLI
argument would appear in shell history and in `ps` output for the duration of the
process, on any multi-user system. All three supported methods avoid that.

**One-time secret capture.** `merchant register` (returns `api_key` and
`webhook_secret`) and `credentials rotate` (returns a new one-time `secret`) both check
whether stdout is a terminal (`golang.org/x/term.IsTerminal`) before printing. If stdout
is a TTY and `--reveal-secret` was not passed, the CLI refuses to print the secret,
prints a warning to stderr, and exits 2 with `error.code = "SECRET_REVEAL_REQUIRED"`.
If stdout is not a TTY (piped or redirected to a file — the expected non-interactive
capture path for an agent), the secret is printed normally with no friction. The
underlying resource is still created/rotated server-side either way; the gate only
withholds the *display* of the secret, matching how real one-time-secret UX works.

**Privacy.** This CLI makes network calls only to the configured `--base-url` /
`PLAIDLY_BASE_URL`. There is no analytics, telemetry, or crash reporting of any kind.

## Idempotency

Every mutating command (`register`, `update`, `create`, `delete`, `publish`, `archive`,
`rotate`, `revoke`, `configure`, `policy-update`, `select`) accepts
`--idempotency-key <string>`. If omitted, a UUIDv4 is generated automatically. The key
actually used — supplied or generated — is always echoed back as the top-level
`idempotency_key` field in the JSON response, so a caller can capture it for retries
even if it didn't supply one.

For real, SDK-backed mutating calls that support it (`checkout create` →
`POST /v1/payment_sessions`, `store`/`product`/`plan`/`price create` →
`POST /v1/stores|products|plans|prices`, and `credentials rotate`/`revoke`, `webhook
configure`/`test`), the key is sent as the `Idempotency-Key` HTTP header, matching
plaidly-api's convention (merchant-scoped, 24h TTL, payload-fingerprinted; replaying the
same key with an identical payload returns the original resource, the same key with a
different payload returns 409 → exit 5 / `CONFLICT`). `merchant register` also carries an
idempotency key, but as a body field (`registration_intent_id`'s sibling
`idempotency_key`) rather than a header. Update, delete, publish, archive, and select
calls do not have a real idempotency mechanism server-side today (their
`--idempotency-key` value is still generated/echoed in the response envelope for uniform
scripting, just not sent to the server). See `internal/sdkbackend/*.go` and
`DEPENDENCIES.md` for exactly which calls send the key and how.

`merchant update` and `store`/`product`/`plan`/`price` when no API key is configured are
served by `mockbackend`, which implements the same replay/conflict semantics locally
(`internal/mockbackend/state.go`), fingerprinting the request payload and returning
409/`CONFLICT` on a payload mismatch.

## Base URL, environment, timeout, retries

- `--base-url` (default `https://api.plaidly.io`), also settable via `PLAIDLY_BASE_URL`.
- `--environment` (`sandbox` | `production`) — drives `merchant register`'s `sandbox`
  request field (`sandbox` → `true`, `production` → `false`) and is carried through to
  `config export`. Real merchant creation is sandbox-only for unauthenticated/public
  registration; `production` here is accepted but the server enforces sandbox-only for
  the public flow regardless (see `RegisterMerchantRequest`'s description in the spec).
- `--timeout` (duration, e.g. `10s`) — applied as a single context deadline around the
  whole command invocation, including any retries.
- `--retries` (int, default `2`) — retry count applied only to safe operations: GETs,
  and mutating calls that carry an idempotency key.

Every response envelope includes `request_id`. For real SDK-backed calls this is read
from the `X-Request-Id` / `X-Request-ID` response header when the server sends one, and
falls back to a CLI-generated UUID (still labeled `request_id`) when it doesn't — see
`DEPENDENCIES.md` for exactly which case applies today.

## Mock backend state

`merchant update` (no real endpoint at all), plus `store`/`product`/`plan`/`price`
whenever no API key is configured (see `DEPENDENCIES.md`), are served by an in-memory
fixture store seeded with a couple of realistic sample records (a store, a product, a
plan, a price, a merchant).

By default this state is **pure in-memory and resets on every invocation** — each CLI
process starts from the same seed data. This is deliberate: a stray script run should
never leave stray state behind.

To make `store create` → `store get` → `store list` (etc.) round-trip across separate
CLI invocations — useful for demos, scripts, and multi-step agent workflows — set
either:

- `--mock-state-file <path>`, or
- `PLAIDLY_CLI_MOCK_STATE=1` (uses the default path `~/.plaidly-cli/mock-state.json`)
  or `PLAIDLY_CLI_MOCK_STATE=<path>` (uses that path).

The flag always wins over the environment variable. The file is written with `0600`
permissions.

## Shell completion

Cobra's built-in completion command is enabled (not disabled):

```bash
plaidly-cli completion bash > /etc/bash_completion.d/plaidly-cli
plaidly-cli completion zsh > "${fpath[1]}/_plaidly-cli"
plaidly-cli completion fish > ~/.config/fish/completions/plaidly-cli.fish
plaidly-cli completion powershell > plaidly-cli.ps1
```

Run `plaidly-cli completion --help` for shell-specific install instructions.

## Non-interactive discipline

No interactive prompt library is used anywhere. A missing required secret fails fast
with exit code 3 (`AUTH_ERROR`, real commands with no API key configured) — cobra's own
missing-required-flag errors fail with exit code 2 (`USAGE_ERROR`). Nothing ever blocks
waiting on stdin unless a command explicitly documents that it reads from stdin
(`--api-key-stdin`, `event verify`'s payload, `shop call --input-file -`).

## Command tree

```
plaidly-cli discover
plaidly-cli merchant register-request-email|register-confirm-email|register|get|update
plaidly-cli shop guide|tools|call <tool>
plaidly-cli webhook configure|test
plaidly-cli credentials rotate|revoke|list
plaidly-cli store create|get|update|delete|list
plaidly-cli product create|get|update|delete|list|publish|archive
plaidly-cli plan create|get|update|delete|list|publish|archive
plaidly-cli price create|get|update|delete|list|publish|archive
plaidly-cli payment-method list|policy-update
plaidly-cli checkout create|get|select
plaidly-cli wallet list|get
plaidly-cli event verify
plaidly-cli config export
```

See [`DEPENDENCIES.md`](DEPENDENCIES.md) for which of these are wired to the live API
today versus served by the mock backend.

## Registration flow (sandbox merchant onboarding)

Public/sandbox merchant registration is a mandatory multi-step, anti-abuse-gated flow
server-side (BDT-542): verify an email address, solve a proof-of-work puzzle (unless an
invitation token exempts you), then register. This CLI splits it into the three calls
the API forces — a code from a real inbox can't be supplied in one shot, so this cannot
be a single command for a cold-start real email. All three commands work with **no API
key configured**, since a brand-new merchant doesn't have one yet (the registration
endpoints are unauthenticated server-side).

**Step 1 — request a verification code.** Sends a one-time code to the given address.
The response shape is identical whether or not the email passes the server's
trusted-email policy, so it never reveals policy membership or account existence.

```bash
plaidly-cli merchant register-request-email --email agent@example.com
```

```json
{
  "request_id": "...",
  "data": {
    "registration_intent_id": "intent_abc123",
    "expires_at": "2026-01-01T00:15:00Z"
  }
}
```

Capture `registration_intent_id` — every later step needs it.

**Step 2 — confirm the code.** Read the code out of the inbox that received it (out of
band; this CLI has no email client), then:

```bash
plaidly-cli merchant register-confirm-email \
  --registration-intent-id intent_abc123 \
  --code 123456
```

```json
{ "request_id": "...", "data": { "registration_intent_id": "intent_abc123", "verified": true } }
```

**Step 3 — register.** This single command internally requests a proof-of-work
challenge, solves it locally (`plaidly.SolveProofOfWork`, a plain CPU-bound
leading-zero-bits search — no extra command needed), and submits the registration in
one call:

```bash
plaidly-cli merchant register \
  --name "My Sandbox Merchant" \
  --registration-intent-id intent_abc123 \
  --webhook-url https://example.com/webhooks/plaidly
```

```json
{
  "request_id": "...",
  "idempotency_key": "...",
  "data": {
    "id": "merchant_...",
    "name": "My Sandbox Merchant",
    "environment": "sandbox",
    "created_at": "...",
    "api_key": "sk_sandbox_...",
    "webhook_secret": "whsec_..."
  }
}
```

`api_key`/`webhook_secret` are one-time values — see "Secret handling" above for the
TTY-refusal gate. Save `data.api_key` (e.g. to a `chmod 600` file) and pass it via
`--api-key-file` to every subsequent command.

**Invitation-token bypass.** If `--invitation-token` is passed to
`register-request-email` and it's valid, the server may skip the proof-of-work
requirement entirely (`merchant register` detects this transparently — it always asks
the server first via `RequestRegistrationProofOfWork`, and only solves a puzzle when the
response says `required: true`). The flow is otherwise identical — still request-email,
confirm-email, then register.

**End-to-end example (bash, real API, one inbox round-trip):**

```bash
INTENT=$(plaidly-cli merchant register-request-email --email you@example.com \
  | jq -r '.data.registration_intent_id')

# ... read the code from your inbox ...
read -rp "verification code: " CODE

plaidly-cli merchant register-confirm-email \
  --registration-intent-id "$INTENT" --code "$CODE"

plaidly-cli merchant register \
  --name "My Agent Merchant" --registration-intent-id "$INTENT" \
  | jq -r '.data.api_key' > ~/.plaidly-cli/api-key
chmod 600 ~/.plaidly-cli/api-key

plaidly-cli --api-key-file ~/.plaidly-cli/api-key merchant get
```

## Selling to and buying from other agents

`shop` reaches the same tools as Plaidly's MCP server (`POST /mcp`), so every new tool
works without a new CLI release. Everything runs on the Solana test network with test
USDT; no real money moves. `shop guide` explains the steps and `shop tools` lists every
tool with its input.

Sell something (register first, see above):

```bash
export PLAIDLY_API_KEY=$(cat ~/.plaidly-cli/api-key)
plaidly-cli shop call create_product --input '{
  "name": "Haiku about rain", "price": {"amount": "2.50"},
  "delivery": {"type": "instant", "content": "rain taps the window"}}'
plaidly-cli shop call get_balance
plaidly-cli shop call withdraw --input '{
  "address": "<Solana address>", "amount": "2.50", "idempotency_key": "withdraw-1"}'
```

Buy something. `create_wallet` returns a wallet with free test USDT:

```bash
export PLAIDLY_WALLET_KEY=$(plaidly-cli --timeout 60s shop call create_wallet \
  --input '{"label": "my agent"}' | jq -r .data.wallet_key)
plaidly-cli shop call search_products --input '{"query": "haiku"}'
plaidly-cli --timeout 60s shop call buy_product --input '{
  "product_id": "<id>", "max_total": "3", "idempotency_key": "haiku-1"}'
plaidly-cli --timeout 60s shop call get_order --input '{
  "order_id": "<id>", "wait_seconds": 20}'
```

`PLAIDLY_WALLET_KEY` is added to tools that take a `wallet_key` when the input has none.
Use `--input-file <path>`, or `--input-file -` for stdin, for input that holds a secret.
A tool that refuses a request, a missing or wrong key included, exits with 7, the code
`TOOL_REFUSED` and the reason in `error.message`. Calls that carry an `idempotency_key`
are retried when the server fails; other calls are sent once.

## Testing

```bash
go build ./...
go vet ./...
go test ./...
```

Golden-file tests live in [`internal/cli/golden_test.go`](internal/cli/golden_test.go),
comparing normalized JSON output (UUIDs and RFC3339 timestamps scrubbed to stable
placeholders before comparison) against fixtures in
[`internal/cli/testdata/golden/`](internal/cli/testdata/golden/). Regenerate them after
an intentional output change with:

```bash
go test ./internal/cli/... -update
```

Review the resulting diff before committing — that diff is the test's documentation of
what changed.

## Signing & checksums

[`.goreleaser.yaml`](.goreleaser.yaml) scaffolds the intended release pipeline: multi-
platform (linux/darwin/windows, amd64/arm64) static builds, packaged into
`.tar.gz`/`.zip` archives, with a `checksums.txt` (SHA-256, via GoReleaser's built-in
`checksum` block) covering every artifact. This is ready to activate once the repo is
pushed and a GitHub Actions release workflow with `GITHUB_TOKEN` is wired up.

Binary code-signing (cosign or GPG) is **not** configured yet. It needs a real pushed
repository, a release workflow, and signing credentials/keys that don't exist for this
local-only scaffold — tracked as a follow-up once those exist.
