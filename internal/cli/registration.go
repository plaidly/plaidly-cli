package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

// newMerchantRegisterCmd is the multi-step, non-interactive-safe
// registration flow (real: BDT-542). It is a subcommand group rather than
// one blocking command because the flow has a genuine out-of-band step
// (checking email for the verification code) that no CLI invocation can
// wait on without violating this CLI's non-interactive discipline. Each
// step is its own composable subcommand a script can drive independently:
//
//  1. request-email-verification -> registration_intent_id (the
//     "next step is out-of-band" signal a script parses before going to
//     fetch the code)
//  2. confirm-email
//  3. request-proof-of-work (skipped server-side, required=false, when the
//     registration intent carries a valid invitation token)
//  4. solve-proof-of-work (pure local computation, no network call)
//  5. finalize (the actual POST /v1/merchants call)
//
// `auto` is an optional convenience that chains steps 2-5 once a caller
// already holds a registration_intent_id and its verification code
// (obtained via step 1 plus whatever out-of-band channel the sandbox uses,
// e.g. plaidly-api's log-mailer output) — it cannot chain step 1 itself
// without blocking on that out-of-band code delivery.
func newMerchantRegisterCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "register",
		Short: "Register a merchant: multi-step email-verification + proof-of-work + finalize flow (real: BDT-542)",
	}
	cmd.AddCommand(newRegisterRequestEmailVerificationCmd(app))
	cmd.AddCommand(newRegisterConfirmEmailCmd(app))
	cmd.AddCommand(newRegisterRequestProofOfWorkCmd(app))
	cmd.AddCommand(newRegisterSolveProofOfWorkCmd(app))
	cmd.AddCommand(newRegisterFinalizeCmd(app))
	cmd.AddCommand(newRegisterAutoCmd(app))
	return cmd
}

func newRegisterRequestEmailVerificationCmd(app *App) *cobra.Command {
	var email, invitationToken string
	cmd := &cobra.Command{
		Use:   "request-email-verification",
		Short: "Step 1: request a one-time email verification code (real: POST /v1/merchants/email-verification)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			out, meta, err := app.Backends.Registration.RequestEmailVerification(ctx, apiclient.RequestEmailVerificationInput{
				IdempotencyKey:  key,
				Email:           email,
				InvitationToken: invitationToken,
			})
			if err != nil {
				return nil, meta, err
			}
			return out, meta, nil
		})
	}
	cmd.Flags().StringVar(&email, "email", "", "email address to verify")
	cmd.Flags().StringVar(&invitationToken, "invitation-token", "", "optional invitation/enrollment token that satisfies the trusted-email policy on its own")
	_ = cmd.MarkFlagRequired("email")
	return cmd
}

func newRegisterConfirmEmailCmd(app *App) *cobra.Command {
	var registrationIntentID, code string
	cmd := &cobra.Command{
		Use:   "confirm-email",
		Short: "Step 2: confirm the one-time code (real: POST /v1/merchants/email-verification/confirm)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			out, meta, err := app.Backends.Registration.ConfirmEmailVerification(ctx, apiclient.ConfirmEmailVerificationInput{
				IdempotencyKey:       key,
				RegistrationIntentID: registrationIntentID,
				Code:                 code,
			})
			if err != nil {
				return nil, meta, err
			}
			return out, meta, nil
		})
	}
	cmd.Flags().StringVar(&registrationIntentID, "registration-intent-id", "", "registration_intent_id from request-email-verification")
	cmd.Flags().StringVar(&code, "code", "", "the one-time code delivered to the email address")
	_ = cmd.MarkFlagRequired("registration-intent-id")
	_ = cmd.MarkFlagRequired("code")
	return cmd
}

func newRegisterRequestProofOfWorkCmd(app *App) *cobra.Command {
	var registrationIntentID string
	cmd := &cobra.Command{
		Use:   "request-proof-of-work",
		Short: "Step 3: request a proof-of-work challenge, or {required:false} if invitation-exempt (real: POST /v1/merchants/registration-proof-of-work)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			out, meta, err := app.Backends.Registration.RequestProofOfWork(ctx, apiclient.RequestProofOfWorkInput{
				IdempotencyKey:       key,
				RegistrationIntentID: registrationIntentID,
			})
			if err != nil {
				return nil, meta, err
			}
			return out, meta, nil
		})
	}
	cmd.Flags().StringVar(&registrationIntentID, "registration-intent-id", "", "registration_intent_id from request-email-verification")
	_ = cmd.MarkFlagRequired("registration-intent-id")
	return cmd
}

func newRegisterSolveProofOfWorkCmd(app *App) *cobra.Command {
	var challenge, algorithmVersion string
	var difficulty, maxIterations int64
	cmd := &cobra.Command{
		Use:   "solve-proof-of-work",
		Short: "Step 4: solve a proof-of-work challenge locally (no network call)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				out, meta, err := app.Backends.ProofOfWork.Solve(ctx, apiclient.SolveProofOfWorkInput{
					AlgorithmVersion: algorithmVersion,
					Challenge:        challenge,
					Difficulty:       difficulty,
					MaxIterations:    maxIterations,
				})
				if err != nil {
					return nil, meta, err
				}
				return out, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&challenge, "challenge", "", "challenge string from request-proof-of-work")
	cmd.Flags().StringVar(&algorithmVersion, "algorithm-version", "sha256-leading-zero-bits-v1", "proof-of-work algorithm identifier")
	cmd.Flags().Int64Var(&difficulty, "difficulty", 0, "required leading zero bits from request-proof-of-work")
	cmd.Flags().Int64Var(&maxIterations, "max-iterations", 0, "cap on brute-force attempts before giving up (default: a generous built-in bound)")
	_ = cmd.MarkFlagRequired("challenge")
	_ = cmd.MarkFlagRequired("difficulty")
	return cmd
}

func newRegisterFinalizeCmd(app *App) *cobra.Command {
	var name, webhookURL, registrationIntentID, challengeID, nonce string
	var sandbox bool
	cmd := &cobra.Command{
		Use:   "finalize",
		Short: "Step 5: register the merchant and receive a one-time api_key/webhook_secret (real: POST /v1/merchants)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execSecretCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			m, meta, err := app.Backends.Merchant.Register(ctx, apiclient.RegisterMerchantInput{
				IdempotencyKey:         key,
				Name:                   name,
				Sandbox:                sandbox,
				WebhookURL:             webhookURL,
				RegistrationIntentID:   registrationIntentID,
				ProofOfWorkChallengeID: challengeID,
				ProofOfWorkNonce:       nonce,
			})
			if err != nil {
				return nil, meta, err
			}
			return m, meta, nil
		})
	}
	cmd.Flags().StringVar(&name, "name", "", "merchant display name")
	cmd.Flags().BoolVar(&sandbox, "sandbox", true, "create this merchant in sandbox mode (testnet-only sessions)")
	cmd.Flags().StringVar(&webhookURL, "webhook-url", "", "optional webhook URL for payment notifications")
	cmd.Flags().StringVar(&registrationIntentID, "registration-intent-id", "", "required for public/sandbox registration: id from request-email-verification, after confirm-email")
	cmd.Flags().StringVar(&challengeID, "proof-of-work-challenge-id", "", "challenge_id from request-proof-of-work, unless invitation-exempt")
	cmd.Flags().StringVar(&nonce, "proof-of-work-nonce", "", "nonce from solve-proof-of-work, unless invitation-exempt")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newRegisterAutoCmd(app *App) *cobra.Command {
	var registrationIntentID, code, name, webhookURL string
	var sandbox bool
	cmd := &cobra.Command{
		Use:   "auto",
		Short: "Convenience: chain confirm-email -> request-proof-of-work -> solve-proof-of-work -> finalize in one call",
		Long: "Chains steps 2-5 of the registration flow. Requires a registration_intent_id\n" +
			"and its verification code already in hand (from a prior\n" +
			"request-email-verification call plus whatever out-of-band channel\n" +
			"delivers the code) — it cannot perform step 1 itself without blocking on\n" +
			"that out-of-band delivery, which this CLI never does.",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		finalizeKey := cliio.ResolveIdempotencyKey(*idemFlag)
		return execSecretCmd(cmd, app, finalizeKey, func(ctx context.Context) (any, apiclient.Meta, error) {
			confirm, meta, err := app.Backends.Registration.ConfirmEmailVerification(ctx, apiclient.ConfirmEmailVerificationInput{
				IdempotencyKey:       cliio.NewIdempotencyKey(),
				RegistrationIntentID: registrationIntentID,
				Code:                 code,
			})
			if err != nil {
				return nil, meta, err
			}
			if !confirm.Verified {
				return nil, meta, apierror.Validation("email verification code was not accepted")
			}

			pow, meta, err := app.Backends.Registration.RequestProofOfWork(ctx, apiclient.RequestProofOfWorkInput{
				IdempotencyKey:       cliio.NewIdempotencyKey(),
				RegistrationIntentID: registrationIntentID,
			})
			if err != nil {
				return nil, meta, err
			}

			var challengeID, nonce string
			if pow.Required {
				challengeID = pow.ChallengeID
				solution, solveMeta, err := app.Backends.ProofOfWork.Solve(ctx, apiclient.SolveProofOfWorkInput{
					AlgorithmVersion: pow.AlgorithmVersion,
					Challenge:        pow.Challenge,
					Difficulty:       pow.Difficulty,
				})
				if err != nil {
					return nil, solveMeta, err
				}
				nonce = solution.Nonce
			}

			m, meta, err := app.Backends.Merchant.Register(ctx, apiclient.RegisterMerchantInput{
				IdempotencyKey:         finalizeKey,
				Name:                   name,
				Sandbox:                sandbox,
				WebhookURL:             webhookURL,
				RegistrationIntentID:   registrationIntentID,
				ProofOfWorkChallengeID: challengeID,
				ProofOfWorkNonce:       nonce,
			})
			if err != nil {
				return nil, meta, err
			}
			return m, meta, nil
		})
	}
	cmd.Flags().StringVar(&registrationIntentID, "registration-intent-id", "", "registration_intent_id from a prior request-email-verification call")
	cmd.Flags().StringVar(&code, "code", "", "the one-time verification code delivered to the email address")
	cmd.Flags().StringVar(&name, "name", "", "merchant display name")
	cmd.Flags().BoolVar(&sandbox, "sandbox", true, "create this merchant in sandbox mode (testnet-only sessions)")
	cmd.Flags().StringVar(&webhookURL, "webhook-url", "", "optional webhook URL for payment notifications")
	_ = cmd.MarkFlagRequired("registration-intent-id")
	_ = cmd.MarkFlagRequired("code")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}
