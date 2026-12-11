package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newPlanCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plan",
		Short: "Manage catalog plans, which belong to a product (real: BDT-223)",
	}
	cmd.AddCommand(newPlanCreateCmd(app))
	cmd.AddCommand(newPlanGetCmd(app))
	cmd.AddCommand(newPlanUpdateCmd(app))
	cmd.AddCommand(newPlanDeleteCmd(app))
	cmd.AddCommand(newPlanListCmd(app))
	cmd.AddCommand(newPlanPublishCmd(app))
	cmd.AddCommand(newPlanArchiveCmd(app))
	return cmd
}

func newPlanCreateCmd(app *App) *cobra.Command {
	var productID, name, slug, entitlementJSON, metadataJSON string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a plan under a product (real: POST /v1/plans)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		entitlement, err := parseJSONMap(entitlementJSON)
		if err != nil {
			return err
		}
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Plan.Create(ctx, apiclient.CreatePlanInput{
				IdempotencyKey: key,
				ProductID:      productID,
				Name:           name,
				Slug:           slug,
				Entitlement:    entitlement,
				Metadata:       metadata,
			})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&productID, "product-id", "", "owning product ID")
	cmd.Flags().StringVar(&name, "name", "", "plan name")
	cmd.Flags().StringVar(&slug, "slug", "", "plan slug")
	cmd.Flags().StringVar(&entitlementJSON, "entitlement", "", "freeform catalog metadata describing what the buyer gets, as a JSON object (not a runtime entitlement system)")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "arbitrary metadata as a JSON object")
	_ = cmd.MarkFlagRequired("product-id")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("slug")
	return cmd
}

func newPlanGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <plan-id>",
		Short: "Fetch a plan by ID (real: GET /v1/plans/{id})",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				p, meta, err := app.Backends.Plan.Get(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return p, meta, nil
			})
		},
	}
}

func newPlanUpdateCmd(app *App) *cobra.Command {
	var id, name, slug, entitlementJSON, metadataJSON string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a plan; only fields present are applied, product_id is immutable (real: PATCH /v1/plans/{id})",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		entitlement, err := parseJSONMap(entitlementJSON)
		if err != nil {
			return err
		}
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		in := apiclient.UpdatePlanInput{ID: id, Entitlement: entitlement, Metadata: metadata}
		if cmd.Flags().Changed("name") {
			in.Name = &name
		}
		if cmd.Flags().Changed("slug") {
			in.Slug = &slug
		}
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		in.IdempotencyKey = key
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Plan.Update(ctx, in)
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "plan ID")
	cmd.Flags().StringVar(&name, "name", "", "new plan name")
	cmd.Flags().StringVar(&slug, "slug", "", "new plan slug")
	cmd.Flags().StringVar(&entitlementJSON, "entitlement", "", "replacement entitlement metadata as a JSON object")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "replacement metadata as a JSON object")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newPlanDeleteCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Hard-delete a plan; only legal for a draft, never-published plan with no archived/published children (real: DELETE /v1/plans/{id})",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			meta, err := app.Backends.Plan.Delete(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return map[string]string{"id": id, "status": "deleted"}, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "plan ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newPlanListCmd(app *App) *cobra.Command {
	var productID, status, cursor string
	var limit int64
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List plans, optionally filtered by product (real: GET /v1/plans)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.Plan.List(ctx, productID, apiclient.CatalogListInput{Status: status, Cursor: cursor, Limit: limit})
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&productID, "product-id", "", "filter by owning product ID")
	cmd.Flags().StringVar(&status, "status", "", "filter by status: draft, published, or archived")
	cmd.Flags().StringVar(&cursor, "cursor", "", "opaque pagination cursor from a previous response's next_cursor")
	cmd.Flags().Int64Var(&limit, "limit", 0, "page size")
	return cmd
}

func newPlanPublishCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "publish",
		Short: "Publish a plan (real: POST /v1/plans/{id}/publish)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Plan.Publish(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "plan ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newPlanArchiveCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Archive a plan; archiving an already-archived plan is a no-op 200 (real: POST /v1/plans/{id}/archive)",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			p, meta, err := app.Backends.Plan.Archive(ctx, apiclient.ResourceIDInput{IdempotencyKey: key, ID: id})
			if err != nil {
				return nil, meta, err
			}
			return p, meta, nil
		})
	}
	cmd.Flags().StringVar(&id, "id", "", "plan ID")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}
