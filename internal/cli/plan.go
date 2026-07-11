package cli

import "github.com/spf13/cobra"

func newPlanCmd(app *App) *cobra.Command {
	return newCatalogCmd(app, "plan", "Manage catalog plans (mock: BDT-223 not yet live)", func(app *App) catalogClient {
		return app.Backends.Plan
	})
}
