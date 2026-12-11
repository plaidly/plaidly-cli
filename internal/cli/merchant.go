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
		Short: "Manage the merchant account",
	}
	cmd.AddCommand(newMerchantRegisterCmd(app))
	cmd.AddCommand(newMerchantGetCmd(app))
	cmd.AddCommand(newMerchantUpdateCmd(app))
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
		Short: "Update the merchant profile (mock: no real update endpoint exists today)",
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
