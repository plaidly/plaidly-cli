package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func newDiscoverCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "discover",
		Short: "Print API discovery metadata (mock: no stable discovery endpoint published yet)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				doc, meta, err := app.Backends.Discovery.Discover(ctx)
				if err != nil {
					return nil, meta, err
				}
				return doc, meta, nil
			})
		},
	}
}
