package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newCredentialsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "credentials",
		Short: "Rotate, revoke, and list API credentials (mock: no real credential-lifecycle endpoints exist)",
	}
	cmd.AddCommand(newCredentialsRotateCmd(app))
	cmd.AddCommand(newCredentialsRevokeCmd(app))
	cmd.AddCommand(newCredentialsListCmd(app))
	return cmd
}

func newCredentialsRotateCmd(app *App) *cobra.Command {
	var credType string
	cmd := &cobra.Command{
		Use:   "rotate",
		Short: "Rotate an api_key or webhook_secret credential, returning a new one-time secret",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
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
	var id string
	cmd := &cobra.Command{
		Use:   "revoke",
		Short: "Revoke a credential by ID",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			c, meta, err := app.Backends.Credentials.Revoke(ctx, apiclient.RevokeCredentialInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return c, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "credential ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newCredentialsListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List credential metadata (never includes secret values)",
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
