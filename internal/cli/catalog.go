package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

type catalogClient interface {
	Create(ctx context.Context, in apiclient.CreateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error)
	Get(ctx context.Context, id string) (*apiclient.CatalogItem, apiclient.Meta, error)
	Update(ctx context.Context, in apiclient.UpdateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error)
	Delete(ctx context.Context, in apiclient.DeleteCatalogItemInput) (apiclient.Meta, error)
	List(ctx context.Context, storeID string) ([]apiclient.CatalogItem, apiclient.Meta, error)
	Publish(ctx context.Context, in apiclient.TransitionCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error)
	Archive(ctx context.Context, in apiclient.TransitionCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error)
}

type catalogClientPicker func(app *App) catalogClient

func newCatalogCmd(app *App, use, short string, pick catalogClientPicker) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
	}
	cmd.AddCommand(newCatalogCreateCmd(app, pick))
	cmd.AddCommand(newCatalogGetCmd(app, pick))
	cmd.AddCommand(newCatalogUpdateCmd(app, pick))
	cmd.AddCommand(newCatalogDeleteCmd(app, pick))
	cmd.AddCommand(newCatalogListCmd(app, pick))
	cmd.AddCommand(newCatalogPublishCmd(app, pick))
	cmd.AddCommand(newCatalogArchiveCmd(app, pick))
	return cmd
}

func newCatalogCreateCmd(app *App, pick catalogClientPicker) *cobra.Command {
	var storeID, name, slug, description, fulfillmentType, metadataJSON string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a catalog item under a store (plan: --store-id is the owning PRODUCT id)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			item, meta, err := pick(app).Create(ctx, apiclient.CreateCatalogItemInput{
				IdempotencyKey:  key,
				StoreID:         storeID,
				Name:            name,
				Slug:            slug,
				Description:     description,
				FulfillmentType: fulfillmentType,
				Metadata:        metadata,
			})
			if err != nil {
				return nil, meta, err
			}
			return item, meta, nil
		})
	}
	cmd.Flags().StringVar(&storeID, "store-id", "", "owning store ID (plan: the owning PRODUCT id, not a store id)")
	cmd.Flags().StringVar(&name, "name", "", "item name")
	cmd.Flags().StringVar(&slug, "slug", "", "URL-safe item slug (real backend: derived from --name when omitted)")
	cmd.Flags().StringVar(&description, "description", "", "item description (plan: mock backend only, no real API field)")
	cmd.Flags().StringVar(&fulfillmentType, "fulfillment-type", "", "fulfillment type, e.g. provisioned_resource or subscription (product only; ignored for plan)")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "arbitrary metadata as a JSON object")
	_ = cmd.MarkFlagRequired("store-id")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newCatalogGetCmd(app *App, pick catalogClientPicker) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Fetch a catalog item by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				item, meta, err := pick(app).Get(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return item, meta, nil
			})
		},
	}
}

func newCatalogUpdateCmd(app *App, pick catalogClientPicker) *cobra.Command {
	var id, name, slug, description, fulfillmentType, metadataJSON string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a catalog item",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		in := apiclient.UpdateCatalogItemInput{ID: id, Metadata: metadata}
		if cmd.Flags().Changed("name") {
			in.Name = &name
		}
		if cmd.Flags().Changed("slug") {
			in.Slug = &slug
		}
		if cmd.Flags().Changed("description") {
			in.Description = &description
		}
		if cmd.Flags().Changed("fulfillment-type") {
			in.FulfillmentType = &fulfillmentType
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		in.IdempotencyKey = key
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			item, meta, err := pick(app).Update(ctx, in)
			if err != nil {
				return nil, meta, err
			}
			return item, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "item ID")
	cmd.Flags().StringVar(&name, "name", "", "new name")
	cmd.Flags().StringVar(&slug, "slug", "", "new URL-safe item slug")
	cmd.Flags().StringVar(&description, "description", "", "new description (plan: mock backend only, no real API field)")
	cmd.Flags().StringVar(&fulfillmentType, "fulfillment-type", "", "new fulfillment type (product only; ignored for plan)")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "replacement metadata as a JSON object")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newCatalogDeleteCmd(app *App, pick catalogClientPicker) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a catalog item",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			meta, err := pick(app).Delete(ctx, apiclient.DeleteCatalogItemInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return map[string]string{"id": id, "status": "deleted"}, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "item ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newCatalogListCmd(app *App, pick catalogClientPicker) *cobra.Command {
	var storeID string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List catalog items, optionally filtered by store",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := pick(app).List(ctx, storeID)
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&storeID, "store-id", "", "filter by owning store ID (plan: the owning PRODUCT id, not a store id)")
	return cmd
}

func newCatalogPublishCmd(app *App, pick catalogClientPicker) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "publish",
		Short: "Transition a catalog item to published",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			item, meta, err := pick(app).Publish(ctx, apiclient.TransitionCatalogItemInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return item, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "item ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newCatalogArchiveCmd(app *App, pick catalogClientPicker) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Transition a catalog item to archived",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			item, meta, err := pick(app).Archive(ctx, apiclient.TransitionCatalogItemInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return item, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "item ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}
