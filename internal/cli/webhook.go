package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newWebhookCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhook",
		Short: "Configure and test the merchant webhook endpoint (real: BDT-542)",
	}
	cmd.AddCommand(newWebhookConfigureCmd(app))
	cmd.AddCommand(newWebhookTestCmd(app))
	return cmd
}

func newWebhookConfigureCmd(app *App) *cobra.Command {
	var url string
	cmd := &cobra.Command{
		Use:   "configure",
		Short: "Set the webhook delivery URL, returning the updated merchant record (real: PUT /v1/me/webhook)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			m, meta, err := app.Backends.Webhook.Configure(ctx, apiclient.ConfigureWebhookInput{IdempotencyKey: key, URL: url})
			if err != nil {
				return nil, meta, err
			}
			return m, meta, nil
		})
	}
	cmd.Flags().StringVar(&url, "url", "", "webhook delivery URL")
	_ = cmd.MarkFlagRequired("url")
	return cmd
}

func newWebhookTestCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "test",
		Short: "Send a test delivery to the configured webhook URL (real: POST /v1/me/webhook/test)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			res, meta, err := app.Backends.Webhook.Test(ctx, apiclient.TestWebhookInput{IdempotencyKey: key})
			if err != nil {
				return nil, meta, err
			}
			return res, meta, nil
		})
	}
	return cmd
}
