package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newPaymentMethodCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "payment-method",
		Short: "List payment methods and update acceptance policy (both real when authenticated)",
	}
	cmd.AddCommand(newPaymentMethodListCmd(app))
	cmd.AddCommand(newPaymentMethodPolicyUpdateCmd(app))
	return cmd
}

func newPaymentMethodListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List enabled chain/token combinations (real: GET /v1/payment_methods)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.PaymentMethod.List(ctx)
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
}

func newPaymentMethodPolicyUpdateCmd(app *App) *cobra.Command {
	var enableChains, enableTokens, enableNetworks []string
	var disableChains, disableTokens, disableNetworks []string
	cmd := &cobra.Command{
		Use:   "policy-update",
		Short: "Update the merchant's payment method acceptance policy (real: PUT /v1/me/payment_method_policy)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.PaymentMethod.PolicyUpdate(ctx, apiclient.UpdatePaymentMethodPolicyInput{
				IdempotencyKey: key,
				Enabled:        parseAssets(enableChains, enableTokens, enableNetworks),
				Disabled:       parseAssets(disableChains, disableTokens, disableNetworks),
			})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringSliceVar(&enableChains, "enable-chain", nil, "chain(s) to enable, aligned by index with --enable-token/--enable-network")
	cmd.Flags().StringSliceVar(&enableTokens, "enable-token", nil, "token(s) to enable")
	cmd.Flags().StringSliceVar(&enableNetworks, "enable-network", nil, "network(s) to enable")
	cmd.Flags().StringSliceVar(&disableChains, "disable-chain", nil, "chain(s) to disable, aligned by index with --disable-token/--disable-network")
	cmd.Flags().StringSliceVar(&disableTokens, "disable-token", nil, "token(s) to disable")
	cmd.Flags().StringSliceVar(&disableNetworks, "disable-network", nil, "network(s) to disable")
	return cmd
}
