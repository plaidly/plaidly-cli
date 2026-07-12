package cli

import "github.com/spf13/cobra"

func newProductCmd(app *App) *cobra.Command {
	return newCatalogCmd(app, "product", "Manage catalog products (real when authenticated, mock fallback otherwise)", func(app *App) catalogClient {
		return app.Backends.Product
	})
}
