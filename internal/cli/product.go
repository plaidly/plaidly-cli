package cli

import "github.com/spf13/cobra"

func newProductCmd(app *App) *cobra.Command {
	return newCatalogCmd(app, "product", "Manage catalog products (mock: BDT-223 not yet live)", func(app *App) catalogClient {
		return app.Backends.Product
	})
}
