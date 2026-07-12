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
		Short: "Manage merchant storefronts (real when authenticated, mock fallback otherwise)",
	}
	cmd.AddCommand(newStoreCreateCmd(app))
	cmd.AddCommand(newStoreGetCmd(app))
	cmd.AddCommand(newStoreUpdateCmd(app))
	cmd.AddCommand(newStoreDeleteCmd(app))
	cmd.AddCommand(newStoreListCmd(app))
	return cmd
}

func newStoreCreateCmd(app *App) *cobra.Command {
	var name, slug, description, displayName, returnURL, locale, metadataJSON, brandingJSON string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a storefront",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		branding, err := parseJSONMap(brandingJSON)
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
				DisplayName:    displayName,
				ReturnURL:      returnURL,
				Locale:         locale,
				Metadata:       metadata,
				Branding:       branding,
			})
			if err != nil {
				return nil, meta, err
			}
			return s, meta, nil
		})
	}
	cmd.Flags().StringVar(&name, "name", "", "store name")
	cmd.Flags().StringVar(&slug, "slug", "", "URL-safe store slug (real backend: derived from --name when omitted)")
	cmd.Flags().StringVar(&description, "description", "", "store description")
	cmd.Flags().StringVar(&displayName, "display-name", "", "store display name (mock backend only: no real API field)")
	cmd.Flags().StringVar(&returnURL, "return-url", "", "buyer return URL after checkout (mock backend only: no real API field)")
	cmd.Flags().StringVar(&locale, "locale", "", "store locale, e.g. en-US (mock backend only: no real API field)")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "arbitrary metadata as a JSON object")
	cmd.Flags().StringVar(&brandingJSON, "branding", "", "branding fields as a JSON object (mock backend only: no real API field)")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newStoreGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <store-id>",
		Short: "Fetch a storefront by ID",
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
	var id, name, slug, description, displayName, returnURL, locale, metadataJSON, brandingJSON string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a storefront",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		branding, err := parseJSONMap(brandingJSON)
		if err != nil {
			return err
		}
		in := apiclient.UpdateStoreInput{ID: id, Metadata: metadata, Branding: branding}
		if cmd.Flags().Changed("name") {
			in.Name = &name
		}
		if cmd.Flags().Changed("slug") {
			in.Slug = &slug
		}
		if cmd.Flags().Changed("description") {
			in.Description = &description
		}
		if cmd.Flags().Changed("display-name") {
			in.DisplayName = &displayName
		}
		if cmd.Flags().Changed("return-url") {
			in.ReturnURL = &returnURL
		}
		if cmd.Flags().Changed("locale") {
			in.Locale = &locale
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
	cmd.Flags().StringVar(&slug, "slug", "", "new URL-safe store slug")
	cmd.Flags().StringVar(&description, "description", "", "new store description")
	cmd.Flags().StringVar(&displayName, "display-name", "", "new display name (mock backend only: no real API field)")
	cmd.Flags().StringVar(&returnURL, "return-url", "", "new return URL (mock backend only: no real API field)")
	cmd.Flags().StringVar(&locale, "locale", "", "new locale (mock backend only: no real API field)")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "replacement metadata as a JSON object")
	cmd.Flags().StringVar(&brandingJSON, "branding", "", "replacement branding as a JSON object (mock backend only: no real API field)")
	_ = cmd.MarkFlagRequired("id")
	return cmd
}

func newStoreDeleteCmd(app *App) *cobra.Command {
	var id string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a storefront",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			meta, err := app.Backends.Store.Delete(ctx, apiclient.DeleteStoreInput{IdempotencyKey: key, ID: id})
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
	return &cobra.Command{
		Use:   "list",
		Short: "List storefronts",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				list, meta, err := app.Backends.Store.List(ctx)
				if err != nil {
					return nil, meta, err
				}
				return list, meta, nil
			})
		},
	}
}
