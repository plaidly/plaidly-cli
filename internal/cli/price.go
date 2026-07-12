package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newPriceCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "price",
		Short: "Manage prices for catalog plans (real when authenticated, mock fallback otherwise; --product-id is a PLAN id, see DEPENDENCIES.md)",
	}
	cmd.AddCommand(newPriceCreateCmd(app))
	cmd.AddCommand(newPriceGetCmd(app))
	cmd.AddCommand(newPriceUpdateCmd(app))
	cmd.AddCommand(newPriceDeleteCmd(app))
	cmd.AddCommand(newPriceListCmd(app))
	cmd.AddCommand(newPricePublishCmd(app))
	cmd.AddCommand(newPriceArchiveCmd(app))
	return cmd
}

func parseAssets(chains, tokens, networks []string) []apiclient.Asset {
	n := len(chains)
	if len(tokens) < n {
		n = len(tokens)
	}
	if len(networks) < n {
		n = len(networks)
	}
	assets := make([]apiclient.Asset, 0, n)
	for i := 0; i < n; i++ {
		assets = append(assets, apiclient.Asset{Chain: chains[i], Token: tokens[i], Network: networks[i]})
	}
	return assets
}

func newPriceCreateCmd(app *App) *cobra.Command {
	var productID, currency, duration, availability string
	var amount float64
	var chains, tokens, networks []string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a price for a product or plan",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Price.Create(ctx, apiclient.CreatePriceInput{
				IdempotencyKey: key,
				ProductID:      productID,
				Amount:         amount,
				Currency:       currency,
				Duration:       duration,
				AcceptedAssets: parseAssets(chains, tokens, networks),
				Availability:   availability,
			})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&productID, "product-id", "", "owning plan ID (real backend: prices belong to a PLAN, not a product)")
	cmd.Flags().Float64Var(&amount, "amount", 0, "price amount (real backend: integer amount in the token's smallest subunit, e.g. 1000000 for 1.00 USDC at 6 decimals)")
	cmd.Flags().StringVar(&currency, "currency", "", "currency/token symbol, e.g. USDC")
	cmd.Flags().StringVar(&duration, "duration", "", "ISO-8601 duration for subscriptions, e.g. P30D (mock backend only: no real API field)")
	cmd.Flags().StringVar(&availability, "availability", "sandbox", "sandbox or production (mock backend only: real backend derives this from the merchant's own sandbox flag)")
	cmd.Flags().StringSliceVar(&chains, "asset-chain", nil, "accepted asset chain(s), aligned by index with --asset-token/--asset-network")
	cmd.Flags().StringSliceVar(&tokens, "asset-token", nil, "accepted asset token(s)")
	cmd.Flags().StringSliceVar(&networks, "asset-network", nil, "accepted asset network(s)")
	_ = cmd.MarkFlagRequired("product-id")
	_ = cmd.MarkFlagRequired("amount")
	_ = cmd.MarkFlagRequired("currency")
	return cmd
}

func newPriceGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Fetch a price by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				p, meta, err := app.Backends.Price.Get(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return p, meta, nil
			})
		},
	}
}

func newPriceUpdateCmd(app *App) *cobra.Command {
	var id, currency, duration, availability string
	var amount float64
	var chains, tokens, networks []string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a price",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		in := apiclient.UpdatePriceInput{ID: id}
		if cmd.Flags().Changed("amount") {
			in.Amount = &amount
		}
		if cmd.Flags().Changed("currency") {
			in.Currency = &currency
		}
		if cmd.Flags().Changed("duration") {
			in.Duration = &duration
		}
		if cmd.Flags().Changed("availability") {
			in.Availability = &availability
		}
		if cmd.Flags().Changed("asset-chain") {
			in.AcceptedAssets = parseAssets(chains, tokens, networks)
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		in.IdempotencyKey = key
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Price.Update(ctx, in)
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "price ID")
	cmd.Flags().Float64Var(&amount, "amount", 0, "new amount (real backend: integer amount in the token's smallest subunit)")
	cmd.Flags().StringVar(&currency, "currency", "", "new currency/token symbol")
	cmd.Flags().StringVar(&duration, "duration", "", "new ISO-8601 duration (mock backend only: no real API field)")
	cmd.Flags().StringVar(&availability, "availability", "", "new availability: sandbox or production (mock backend only)")
	cmd.Flags().StringSliceVar(&chains, "asset-chain", nil, "replacement accepted asset chain(s)")
	cmd.Flags().StringSliceVar(&tokens, "asset-token", nil, "replacement accepted asset token(s)")
	cmd.Flags().StringSliceVar(&networks, "asset-network", nil, "replacement accepted asset network(s)")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newPriceDeleteCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a price",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			meta, err := app.Backends.Price.Delete(ctx, apiclient.DeletePriceInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return map[string]string{"id": id, "status": "deleted"}, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "price ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newPriceListCmd(app *App) *cobra.Command {
	var productID string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List prices, optionally filtered by product/plan",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.Price.List(ctx, productID)
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&productID, "product-id", "", "filter by owning product or plan ID")
	return cmd
}

func newPricePublishCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "publish",
		Short: "Transition a price to published",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Price.Publish(ctx, apiclient.TransitionPriceInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "price ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newPriceArchiveCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Transition a price to archived",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Price.Archive(ctx, apiclient.TransitionPriceInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "price ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}
