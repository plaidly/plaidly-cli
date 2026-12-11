package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newProductCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "product",
		Short: "Manage catalog products, which belong to a store (real: BDT-223)",
	}
	cmd.AddCommand(newProductCreateCmd(app))
	cmd.AddCommand(newProductGetCmd(app))
	cmd.AddCommand(newProductUpdateCmd(app))
	cmd.AddCommand(newProductDeleteCmd(app))
	cmd.AddCommand(newProductListCmd(app))
	cmd.AddCommand(newProductPublishCmd(app))
	cmd.AddCommand(newProductArchiveCmd(app))
	return cmd
}

func newProductCreateCmd(app *App) *cobra.Command {
	var storeID, name, slug, fulfillmentType, description, metadataJSON string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a product under a store (real: POST /v1/products)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Product.Create(ctx, apiclient.CreateProductInput{
				IdempotencyKey:  key,
				StoreID:         storeID,
				Name:            name,
				Slug:            slug,
				FulfillmentType: fulfillmentType,
				Description:     description,
				Metadata:        metadata,
			})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&storeID, "store-id", "", "owning store ID")
	cmd.Flags().StringVar(&name, "name", "", "product name")
	cmd.Flags().StringVar(&slug, "slug", "", "product slug")
	cmd.Flags().StringVar(&fulfillmentType, "fulfillment-type", "", "one_time, subscription, metered, or service")
	cmd.Flags().StringVar(&description, "description", "", "product description")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "arbitrary metadata as a JSON object")
	_ = cmd.MarkFlagRequired("store-id")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("slug")
	_ = cmd.MarkFlagRequired("fulfillment-type")
	return cmd
}

func newProductGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <product-id>",
		Short: "Fetch a product by ID (real: GET /v1/products/{id})",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				p, meta, err := app.Backends.Product.Get(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return p, meta, nil
			})
		},
	}
}

func newProductUpdateCmd(app *App) *cobra.Command {
	var id, name, slug, fulfillmentType, description, metadataJSON string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a product; only fields present are applied, store_id is immutable (real: PATCH /v1/products/{id})",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		in := apiclient.UpdateProductInput{ID: id, Metadata: metadata}
		if cmd.Flags().Changed("name") {
			in.Name = &name
		}
		if cmd.Flags().Changed("slug") {
			in.Slug = &slug
		}
		if cmd.Flags().Changed("fulfillment-type") {
			in.FulfillmentType = &fulfillmentType
		}
		if cmd.Flags().Changed("description") {
			in.Description = &description
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		in.IdempotencyKey = key
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Product.Update(ctx, in)
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "product ID")
	cmd.Flags().StringVar(&name, "name", "", "new product name")
	cmd.Flags().StringVar(&slug, "slug", "", "new product slug")
	cmd.Flags().StringVar(&fulfillmentType, "fulfillment-type", "", "new fulfillment type")
	cmd.Flags().StringVar(&description, "description", "", "new product description")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "replacement metadata as a JSON object")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newProductDeleteCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Hard-delete a product; only legal for a draft, never-published product with no archived/published children (real: DELETE /v1/products/{id})",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			meta, err := app.Backends.Product.Delete(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return map[string]string{"id": id, "status": "deleted"}, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "product ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newProductListCmd(app *App) *cobra.Command {
	var storeID, status, cursor string
	var limit int64
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List products, optionally filtered by store (real: GET /v1/products)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.Product.List(ctx, storeID, apiclient.CatalogListInput{Status: status, Cursor: cursor, Limit: limit})
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&storeID, "store-id", "", "filter by owning store ID")
	cmd.Flags().StringVar(&status, "status", "", "filter by status: draft, published, or archived")
	cmd.Flags().StringVar(&cursor, "cursor", "", "opaque pagination cursor from a previous response's next_cursor")
	cmd.Flags().Int64Var(&limit, "limit", 0, "page size")
	return cmd
}

func newProductPublishCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "publish",
		Short: "Publish a product (real: POST /v1/products/{id}/publish)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Product.Publish(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "product ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newProductArchiveCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Archive a product; archiving an already-archived product is a no-op 200 (real: POST /v1/products/{id}/archive)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Product.Archive(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "product ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}
