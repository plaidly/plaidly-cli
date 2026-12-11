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
		Short: "Manage prices, which belong to a plan (real: BDT-223)",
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

func newPriceCreateCmd(app *App) *cobra.Command {
	var planID, amountSubunits, currencyOrToken, metadataJSON string
	var allowedPaymentMethods []string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a price for a plan (real: POST /v1/prices)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Price.Create(ctx, apiclient.CreatePriceInput{
				IdempotencyKey:        key,
				PlanID:                planID,
				AmountSubunits:        amountSubunits,
				CurrencyOrToken:       currencyOrToken,
				AllowedPaymentMethods: allowedPaymentMethods,
				Metadata:              metadata,
			})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&planID, "plan-id", "", "owning plan ID")
	cmd.Flags().StringVar(&amountSubunits, "amount-subunits", "", "integer amount in the smallest token/currency subunit, as a decimal string (e.g. 1000000 for 1 USDC)")
	cmd.Flags().StringVar(&currencyOrToken, "currency-or-token", "", "currency/token symbol this price is denominated in, e.g. USDC")
	cmd.Flags().StringSliceVar(&allowedPaymentMethods, "allowed-payment-method", nil, "canonical chain:network:token identity string(s) (e.g. solana:mainnet:USDC); omit to defer to the merchant-wide payment policy")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "arbitrary metadata as a JSON object")
	_ = cmd.MarkFlagRequired("plan-id")
	_ = cmd.MarkFlagRequired("amount-subunits")
	_ = cmd.MarkFlagRequired("currency-or-token")
	return cmd
}

func newPriceGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <price-id>",
		Short: "Fetch a price by ID (real: GET /v1/prices/{id})",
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
	var id, amountSubunits, currencyOrToken, metadataJSON string
	var allowedPaymentMethods []string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a price; only fields present are applied, plan_id is immutable (real: PATCH /v1/prices/{id})",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		in := apiclient.UpdatePriceInput{ID: id, Metadata: metadata}
		if cmd.Flags().Changed("amount-subunits") {
			in.AmountSubunits = &amountSubunits
		}
		if cmd.Flags().Changed("currency-or-token") {
			in.CurrencyOrToken = &currencyOrToken
		}
		if cmd.Flags().Changed("allowed-payment-method") {
			in.AllowedPaymentMethods = allowedPaymentMethods
			in.AllowedPaymentMethodsSet = true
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
	cmd.Flags().StringVar(&amountSubunits, "amount-subunits", "", "new integer amount in the smallest subunit, as a decimal string")
	cmd.Flags().StringVar(&currencyOrToken, "currency-or-token", "", "new currency/token symbol")
	cmd.Flags().StringSliceVar(&allowedPaymentMethods, "allowed-payment-method", nil, "replacement canonical chain:network:token identity string(s)")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "replacement metadata as a JSON object")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newPriceDeleteCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Hard-delete a price; only legal for a draft, never-published price (real: DELETE /v1/prices/{id})",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			meta, err := app.Backends.Price.Delete(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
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
	var planID, status, cursor string
	var limit int64
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List prices, optionally filtered by plan (real: GET /v1/prices)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.Price.List(ctx, planID, apiclient.CatalogListInput{Status: status, Cursor: cursor, Limit: limit})
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&planID, "plan-id", "", "filter by owning plan ID")
	cmd.Flags().StringVar(&status, "status", "", "filter by status: draft, published, or archived")
	cmd.Flags().StringVar(&cursor, "cursor", "", "opaque pagination cursor from a previous response's next_cursor")
	cmd.Flags().Int64Var(&limit, "limit", 0, "page size")
	return cmd
}

func newPricePublishCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "publish",
		Short: "Publish a price (real: POST /v1/prices/{id}/publish)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Price.Publish(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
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
		Short: "Archive a price; archiving an already-archived price is a no-op 200 (real: POST /v1/prices/{id}/archive)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Price.Archive(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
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
