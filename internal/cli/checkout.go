package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newCheckoutCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "checkout",
		Short: "Create and manage payment checkouts (real create/get, mock rail selection)",
	}
	cmd.AddCommand(newCheckoutCreateCmd(app))
	cmd.AddCommand(newCheckoutGetCmd(app))
	cmd.AddCommand(newCheckoutSelectCmd(app))
	return cmd
}

func newCheckoutCreateCmd(app *App) *cobra.Command {
	var amount float64
	var expiresIn, chain, token, network, metadataJSON string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a payment checkout (real: POST /v1/payment_sessions)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			c, meta, err := app.Backends.Checkout.Create(ctx, apiclient.CreateCheckoutInput{
				IdempotencyKey: key,
				Amount:         amount,
				ExpiresIn:      expiresIn,
				PaymentMethod:  apiclient.Asset{Chain: chain, Token: token, Network: network},
				Metadata:       metadata,
			})
			if err != nil {
				return nil, meta, err
			}
			return c, meta, nil
		})
	}
	cmd.Flags().Float64Var(&amount, "amount", 0, "expected payment amount")
	cmd.Flags().StringVar(&expiresIn, "expires-in", "15m", "duration until the checkout expires, e.g. 15m")
	cmd.Flags().StringVar(&chain, "chain", "", "payment chain, e.g. solana")
	cmd.Flags().StringVar(&token, "token", "", "payment token, e.g. USDC")
	cmd.Flags().StringVar(&network, "network", "", "payment network, e.g. mainnet")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "arbitrary metadata as a JSON object")
	_ = cmd.MarkFlagRequired("amount")
	_ = cmd.MarkFlagRequired("chain")
	_ = cmd.MarkFlagRequired("token")
	_ = cmd.MarkFlagRequired("network")
	return cmd
}

func newCheckoutGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <checkout-id>",
		Short: "Fetch a checkout by ID (real: GET /v1/payment_sessions/{id})",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				c, meta, err := app.Backends.Checkout.Get(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return c, meta, nil
			})
		},
	}
}

func newCheckoutSelectCmd(app *App) *cobra.Command {
	var checkoutID, chain, token, network string
	cmd := &cobra.Command{
		Use:   "select",
		Short: "Select a payment rail for an existing checkout (mock: no real endpoint yet)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			c, meta, err := app.Backends.Checkout.Select(ctx, apiclient.SelectCheckoutInput{
				IdempotencyKey: key,
				CheckoutID:     checkoutID,
				PaymentMethod:  apiclient.Asset{Chain: chain, Token: token, Network: network},
			})
			if err != nil {
				return nil, meta, err
			}
			return c, meta, nil
		})
	}
	cmd.Flags().StringVar(&checkoutID, "checkout-id", "", "checkout ID")
	cmd.Flags().StringVar(&chain, "chain", "", "selected payment chain")
	cmd.Flags().StringVar(&token, "token", "", "selected payment token")
	cmd.Flags().StringVar(&network, "network", "", "selected payment network")
	_ = cmd.MarkFlagRequired("checkout-id")
	_ = cmd.MarkFlagRequired("chain")
	_ = cmd.MarkFlagRequired("token")
	_ = cmd.MarkFlagRequired("network")
	return cmd
}
