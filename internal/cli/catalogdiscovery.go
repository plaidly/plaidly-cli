package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// newCatalogCmd is the public, no-auth buyer-agent discovery surface: browse
// a merchant's published catalog and resolve a published price into a
// checkout intent ready for POST /v1/payment_sessions. Bonus scope beyond
// BDT-542/BDT-223's merchant-side CRUD (store/product/plan/price) — see
// DEPENDENCIES.md.
func newCatalogCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "catalog",
		Short: "Public buyer-agent catalog discovery (real): browse a merchant's published products and resolve a price for checkout",
	}
	cmd.AddCommand(newCatalogListProductsCmd(app))
	cmd.AddCommand(newCatalogGetProductCmd(app))
	cmd.AddCommand(newCatalogResolvePriceCmd(app))
	return cmd
}

func newCatalogListProductsCmd(app *App) *cobra.Command {
	var merchantID, query, cursor string
	var sandbox bool
	var limit int64
	cmd := &cobra.Command{
		Use:   "list-products",
		Short: "List a merchant's published products, with nested published plans/prices (real: GET /v1/catalog/products). No auth required.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.CatalogDiscovery.ListProducts(ctx, apiclient.ListCatalogProductsInput{
					MerchantID: merchantID,
					Sandbox:    sandbox,
					Query:      query,
					Cursor:     cursor,
					Limit:      limit,
				})
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&merchantID, "merchant-id", "", "merchant ID to browse")
	cmd.Flags().BoolVar(&sandbox, "sandbox", false, "browse the merchant's sandbox catalog instead of live")
	cmd.Flags().StringVar(&query, "q", "", "free-text search over product name/description")
	cmd.Flags().StringVar(&cursor, "cursor", "", "opaque pagination cursor from a previous response's next_cursor")
	cmd.Flags().Int64Var(&limit, "limit", 0, "page size")
	_ = cmd.MarkFlagRequired("merchant-id")
	return cmd
}

func newCatalogGetProductCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get-product <product-id>",
		Short: "Fetch a single published product, with nested published plans/prices (real: GET /v1/catalog/products/{id}). No auth required.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				p, meta, err := app.Backends.CatalogDiscovery.GetProduct(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return p, meta, nil
			})
		},
	}
}

func newCatalogResolvePriceCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "resolve-price <price-id>",
		Short: "Resolve a published price into a checkout intent ready for checkout create (real: POST /v1/catalog/prices/{id}/checkout-intent). No auth required.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				intent, meta, err := app.Backends.CatalogDiscovery.ResolveCheckoutIntent(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return intent, meta, nil
			})
		},
	}
}
