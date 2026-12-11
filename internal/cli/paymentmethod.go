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
		Short: "List payment methods and manage the merchant's acceptance policy (real)",
	}
	cmd.AddCommand(newPaymentMethodListCmd(app))
	cmd.AddCommand(newPaymentMethodPolicyGetCmd(app))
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

func newPaymentMethodPolicyGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "policy-get",
		Short: "Get the merchant's payment-method policy plus live eligibility per identity (real: GET /v1/me/payment_method_policy)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				state, meta, err := app.Backends.PaymentMethod.PolicyGet(ctx)
				if err != nil {
					return nil, meta, err
				}
				return state, meta, nil
			})
		},
	}
}

func newPaymentMethodPolicyUpdateCmd(app *App) *cobra.Command {
	var enableChains, enableTokens, enableNetworks []string
	cmd := &cobra.Command{
		Use:   "policy-update",
		Short: "Replace the merchant's FULL desired set of enabled identities (real: PUT /v1/me/payment_method_policy). Anything not listed is disabled; an empty set disables everything.",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			enabled := make([]apiclient.PaymentMethodPolicyIdentity, 0, len(enableChains))
			for _, a := range parseAssets(enableChains, enableTokens, enableNetworks) {
				enabled = append(enabled, apiclient.PaymentMethodPolicyIdentity{Chain: a.Chain, Token: a.Token, Network: a.Network})
			}
			p, meta, err := app.Backends.PaymentMethod.PolicyUpdate(ctx, apiclient.UpdatePaymentMethodPolicyInput{
				IdempotencyKey: key,
				Enabled:        enabled,
			})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringSliceVar(&enableChains, "enable-chain", nil, "chain(s) in the full desired enabled set, aligned by index with --enable-token/--enable-network")
	cmd.Flags().StringSliceVar(&enableTokens, "enable-token", nil, "token(s) in the full desired enabled set")
	cmd.Flags().StringSliceVar(&enableNetworks, "enable-network", nil, "network(s) in the full desired enabled set")
	return cmd
}
