package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func newWalletCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wallet",
		Short: "Inspect merchant wallets (real: GET /v1/wallets)",
	}
	cmd.AddCommand(newWalletListCmd(app))
	cmd.AddCommand(newWalletGetCmd(app))
	return cmd
}

func newWalletListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List wallets for the authenticated merchant",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.Wallet.List(ctx)
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
}

func newWalletGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <wallet-id>",
		Short: "Fetch a wallet by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				w, meta, err := app.Backends.Wallet.Get(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return w, meta, nil
			})
		},
	}
}
