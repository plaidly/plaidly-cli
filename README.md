# plaidly-cli

A non-interactive command-line client for the Plaidly crypto payments API, built for
AI agents and scripts rather than humans typing at a terminal. Every command emits a
single JSON object to stdout and exits with a stable, documented exit code.

Part of Linear epic BDT-541 ("AI-first Plaidly"), ticket BDT-544.

## Architecture

Every resource group (merchant, webhook, credentials, store, product, plan, price,
payment-method, checkout, wallet, event, discovery) is defined as a small Go interface
in [`internal/apiclient`](internal/apiclient). There are two implementations:

- [`internal/sdkbackend`](internal/sdkbackend) wraps the official
  [`plaidly-go`](https://github.com/plaidly/plaidly-go) SDK for endpoints that are real
  and stable today.
- [`internal/mockbackend`](internal/mockbackend) is an in-memory (optionally
  file-persisted) fixture store used for resource groups that are designed but not yet
  built server-side (BDT-542, BDT-223).

Command construction happens once, in [`internal/cli/app.go`](internal/cli/app.go)
(`buildApp`), which wires each interface field on the `Backends` struct to either a
`sdkbackend` or `mockbackend` implementation (or, for groups that mix real and mock
methods, a small composite from [`internal/apiclient/compose.go`](internal/apiclient/compose.go)).
This is the **one place** that needs to change when BDT-542 or BDT-223 ship: swap the
relevant `mockbackend.New...()` call for a `sdkbackend.New...()` call. Nothing in
`internal/cli/*.go` (the cobra command layer) needs to change, since commands only ever
depend on the small interfaces. See [`DEPENDENCIES.md`](DEPENDENCIES.md) for the
command-by-command real/mock breakdown and exactly what unblocks each mock.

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

For the one real, SDK-backed mutating call today (`checkout create` →
`POST /v1/payment_sessions`), the key is sent as the `Idempotency-Key` HTTP header,
matching plaidly-api's convention (merchant-scoped, 24h TTL, payload-fingerprinted;
replaying the same key with an identical payload returns the original resource, the
same key with a different payload returns 409 → exit 5 / `CONFLICT`). See
`internal/sdkbackend/checkout.go` and `DEPENDENCIES.md` for how this was wired.

Mock-backed mutating commands implement the same replay/conflict semantics locally
(`internal/mockbackend/state.go`), fingerprinting the request payload and returning
409/`CONFLICT` on a payload mismatch, so idempotency behavior is exercisable and
testable end-to-end even before BDT-542/BDT-223 ship.

## Base URL, environment, timeout, retries

- `--base-url` (default `https://api.plaidly.io`), also settable via `PLAIDLY_BASE_URL`.
- `--environment` (`sandbox` | `production`) — informational metadata carried through
  to `config export`; no real API-side sandbox/production gate exists yet to enforce
  against, so this is pass-through today rather than a hard guardrail.
- `--timeout` (duration, e.g. `10s`) — applied as a single context deadline around the
  whole command invocation, including any retries.
- `--retries` (int, default `2`) — retry count applied only to safe operations: GETs,
  and mutating calls that carry an idempotency key.

Every response envelope includes `request_id`. For real SDK-backed calls this is read
from the `X-Request-Id` / `X-Request-ID` response header when the server sends one, and
falls back to a CLI-generated UUID (still labeled `request_id`) when it doesn't — see
`DEPENDENCIES.md` for exactly which case applies today.

## Mock backend state

Resource groups that aren't real API endpoints yet (see `DEPENDENCIES.md`) are served
by an in-memory fixture store seeded with a couple of realistic sample records
(a store, a product, a plan, a price, a merchant, credentials).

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
(`--api-key-stdin`, `event verify`'s payload).

## Command tree

```
plaidly-cli discover
plaidly-cli merchant register|get|update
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
