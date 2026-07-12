package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newMerchantCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "merchant",
		Short: "Manage the sandbox merchant account",
	}
	cmd.AddCommand(newMerchantRegisterRequestEmailCmd(app))
	cmd.AddCommand(newMerchantRegisterConfirmEmailCmd(app))
	cmd.AddCommand(newMerchantRegisterCmd(app))
	cmd.AddCommand(newMerchantGetCmd(app))
	cmd.AddCommand(newMerchantUpdateCmd(app))
	return cmd
}

func newMerchantRegisterRequestEmailCmd(app *App) *cobra.Command {
	var email, invitationToken string
	cmd := &cobra.Command{
		Use:   "register-request-email",
		Short: "Step 1/3 of sandbox registration: request an email verification code (real: POST /v1/merchants/email-verification)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				intent, meta, err := app.Backends.Registration.RequestEmail(ctx, apiclient.RequestEmailVerificationInput{
					Email:           email,
					InvitationToken: invitationToken,
				})
				if err != nil {
					return nil, meta, err
				}
				return intent, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&email, "email", "", "email address to verify")
	cmd.Flags().StringVar(&invitationToken, "invitation-token", "", "optional invitation/enrollment token that bypasses the trusted-email and proof-of-work requirements")
	_ = cmd.MarkFlagRequired("email")
	return cmd
}

func newMerchantRegisterConfirmEmailCmd(app *App) *cobra.Command {
	var registrationIntentID, code string
	cmd := &cobra.Command{
		Use:   "register-confirm-email",
		Short: "Step 2/3 of sandbox registration: confirm the emailed one-time code (real: POST /v1/merchants/email-verification/confirm)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				conf, meta, err := app.Backends.Registration.ConfirmEmail(ctx, apiclient.ConfirmEmailVerificationInput{
					RegistrationIntentID: registrationIntentID,
					Code:                 code,
				})
				if err != nil {
					return nil, meta, err
				}
				return conf, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&registrationIntentID, "registration-intent-id", "", "registration_intent_id returned by register-request-email")
	cmd.Flags().StringVar(&code, "code", "", "one-time verification code delivered to the email address")
	_ = cmd.MarkFlagRequired("registration-intent-id")
	_ = cmd.MarkFlagRequired("code")
	return cmd
}

func newMerchantRegisterCmd(app *App) *cobra.Command {
	var name, email, webhookURL, environment, registrationIntentID string
	cmd := &cobra.Command{
		Use:   "register",
		Short: "Step 3/3 of sandbox registration: solve proof-of-work (if required) and register (real: POST /v1/merchants)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execSecretCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			m, meta, err := app.Backends.Merchant.Register(ctx, apiclient.RegisterMerchantInput{
				IdempotencyKey:       key,
				Name:                 name,
				Email:                email,
				WebhookURL:           webhookURL,
				Environment:          environment,
				RegistrationIntentID: registrationIntentID,
			})
			if err != nil {
				return nil, meta, err
			}
			return m, meta, nil
		})
	}
	cmd.Flags().StringVar(&name, "name", "", "merchant display name")
	cmd.Flags().StringVar(&email, "email", "", "merchant contact email (informational only: already captured by register-request-email)")
	cmd.Flags().StringVar(&webhookURL, "webhook-url", "", "webhook delivery URL")
	cmd.Flags().StringVar(&environment, "merchant-environment", "sandbox", "sandbox or production")
	cmd.Flags().StringVar(&registrationIntentID, "registration-intent-id", "", "registration_intent_id from register-request-email, after register-confirm-email has verified it (omitting it returns a descriptive VALIDATION_ERROR rather than a generic usage error)")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newMerchantGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get",
		Short: "Fetch the authenticated merchant profile (real: GET /v1/me)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				m, meta, err := app.Backends.Merchant.Get(ctx)
				if err != nil {
					return nil, meta, err
				}
				return m, meta, nil
			})
		},
	}
}

func newMerchantUpdateCmd(app *App) *cobra.Command {
	var name, email, webhookURL string
	var setName, setEmail, setWebhookURL bool
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update the sandbox merchant profile (mock: no real name/email update endpoint exists; see webhook configure for the webhook URL)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.PreRunE = func(cmd *cobra.Command, args []string) error {
		setName = cmd.Flags().Changed("name")
		setEmail = cmd.Flags().Changed("email")
		setWebhookURL = cmd.Flags().Changed("webhook-url")
		return nil
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		in := apiclient.UpdateMerchantInput{IdempotencyKey: key}
		if setName {
			in.Name = &name
		}
		if setEmail {
			in.Email = &email
		}
		if setWebhookURL {
			in.WebhookURL = &webhookURL
		}
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			m, meta, err := app.Backends.Merchant.Update(ctx, in)
			if err != nil {
				return nil, meta, err
			}
			return m, meta, nil
		})
	}
	cmd.Flags().StringVar(&name, "name", "", "new merchant display name")
	cmd.Flags().StringVar(&email, "email", "", "new merchant contact email")
	cmd.Flags().StringVar(&webhookURL, "webhook-url", "", "new webhook delivery URL")
	return cmd
}
