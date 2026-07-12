package cli

import "github.com/spf13/cobra"

func newPlanCmd(app *App) *cobra.Command {
	return newCatalogCmd(app, "plan", "Manage catalog plans (real when authenticated, mock fallback otherwise; --store-id is a PRODUCT id, see DEPENDENCIES.md)", func(app *App) catalogClient {
		return app.Backends.Plan
	})
}
