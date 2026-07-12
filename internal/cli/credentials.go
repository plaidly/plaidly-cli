package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newCredentialsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "credentials",
		Short: "Rotate, revoke, and inspect the merchant's api_key and webhook_secret credential status",
	}
	cmd.AddCommand(newCredentialsRotateCmd(app))
	cmd.AddCommand(newCredentialsRevokeCmd(app))
	cmd.AddCommand(newCredentialsListCmd(app))
	return cmd
}

func validateCredentialType(t string) error {
	if t != "api_key" && t != "webhook_secret" {
		return apierror.Validation("type must be api_key or webhook_secret")
	}
	return nil
}

func newCredentialsRotateCmd(app *App) *cobra.Command {
	var credType string
	cmd := &cobra.Command{
		Use:   "rotate",
		Short: "Rotate an api_key or webhook_secret credential, returning a new one-time secret",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if err := validateCredentialType(credType); err != nil {
			return err
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execSecretCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			rc, meta, err := app.Backends.Credentials.Rotate(ctx, apiclient.RotateCredentialInput{IdempotencyKey: key, Type: credType})
			if err != nil {
				return nil, meta, err
			}
			return rc, meta, nil
		})
	}
	cmd.Flags().StringVar(&credType, "type", "", "credential type: api_key or webhook_secret")
	_ = cmd.MarkFlagRequired("type")
	return cmd
}

func newCredentialsRevokeCmd(app *App) *cobra.Command {
	var credType string
	cmd := &cobra.Command{
		Use:   "revoke",
		Short: "Revoke the previous overlapping api_key or webhook_secret credential from the last rotation",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if err := validateCredentialType(credType); err != nil {
			return err
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			c, meta, err := app.Backends.Credentials.Revoke(ctx, apiclient.RevokeCredentialInput{IdempotencyKey: key, Type: credType})
			if err != nil {
				return nil, meta, err
			}
			return c, meta, nil
		})
	}
	cmd.Flags().StringVar(&credType, "type", "", "credential type: api_key or webhook_secret")
	_ = cmd.MarkFlagRequired("type")
	return cmd
}

func newCredentialsListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Show status for both credential slots (api_key, webhook_secret); never includes secret values",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.Credentials.List(ctx)
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
}
