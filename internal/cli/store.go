package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newStoreCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "store",
		Short: "Manage merchant storefronts (real: BDT-223)",
	}
	cmd.AddCommand(newStoreCreateCmd(app))
	cmd.AddCommand(newStoreGetCmd(app))
	cmd.AddCommand(newStoreUpdateCmd(app))
	cmd.AddCommand(newStoreDeleteCmd(app))
	cmd.AddCommand(newStoreListCmd(app))
	cmd.AddCommand(newStorePublishCmd(app))
	cmd.AddCommand(newStoreArchiveCmd(app))
	return cmd
}

func newStoreCreateCmd(app *App) *cobra.Command {
	var name, slug, description, metadataJSON string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a store (real: POST /v1/stores)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			s, meta, err := app.Backends.Store.Create(ctx, apiclient.CreateStoreInput{
				IdempotencyKey: key,
				Name:           name,
				Slug:           slug,
				Description:    description,
				Metadata:       metadata,
			})
			if err != nil {
				return nil, meta, err
			}
			return s, meta, nil
		})
	}
	cmd.Flags().StringVar(&name, "name", "", "store name")
	cmd.Flags().StringVar(&slug, "slug", "", "store slug")
	cmd.Flags().StringVar(&description, "description", "", "store description")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "arbitrary metadata as a JSON object")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("slug")
	return cmd
}

func newStoreGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <store-id>",
		Short: "Fetch a store by ID (real: GET /v1/stores/{id})",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				s, meta, err := app.Backends.Store.Get(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return s, meta, nil
			})
		},
	}
}

func newStoreUpdateCmd(app *App) *cobra.Command {
	var id, name, slug, description, metadataJSON string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a store; only fields present are applied (real: PATCH /v1/stores/{id})",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		in := apiclient.UpdateStoreInput{ID: id, Metadata: metadata}
		if cmd.Flags().Changed("name") {
			in.Name = &name
		}
		if cmd.Flags().Changed("slug") {
			in.Slug = &slug
		}
		if cmd.Flags().Changed("description") {
			in.Description = &description
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		in.IdempotencyKey = key
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			s, meta, err := app.Backends.Store.Update(ctx, in)
			if err != nil {
				return nil, meta, err
			}
			return s, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "store ID")
	cmd.Flags().StringVar(&name, "name", "", "new store name")
	cmd.Flags().StringVar(&slug, "slug", "", "new store slug")
	cmd.Flags().StringVar(&description, "description", "", "new store description")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "replacement metadata as a JSON object")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newStoreDeleteCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Hard-delete a store; only legal for a draft, never-published store with no archived/published children (real: DELETE /v1/stores/{id})",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			meta, err := app.Backends.Store.Delete(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return map[string]string{"id": id, "status": "deleted"}, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "store ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newStoreListCmd(app *App) *cobra.Command {
	var status, cursor string
	var limit int64
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List stores (real: GET /v1/stores)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.Store.List(ctx, apiclient.CatalogListInput{Status: status, Cursor: cursor, Limit: limit})
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "filter by status: draft, published, or archived")
	cmd.Flags().StringVar(&cursor, "cursor", "", "opaque pagination cursor from a previous response's next_cursor")
	cmd.Flags().Int64Var(&limit, "limit", 0, "page size")
	return cmd
}

func newStorePublishCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "publish",
		Short: "Publish a store so it becomes visible to buyer-agent discovery (real: POST /v1/stores/{id}/publish)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			s, meta, err := app.Backends.Store.Publish(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return s, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "store ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newStoreArchiveCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Archive a store; archiving an already-archived store is a no-op 200 (real: POST /v1/stores/{id}/archive)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			s, meta, err := app.Backends.Store.Archive(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return s, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "store ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}
