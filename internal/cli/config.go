package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func newConfigCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect the CLI's resolved configuration",
	}
	cmd.AddCommand(newConfigExportCmd(app))
	return cmd
}

func newConfigExportCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "export",
		Short: "Print the effective resolved configuration (real: local only, no network call)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				resolved := apiclient.ResolvedConfig{
					BaseURL:          app.Cfg.BaseURL,
					Environment:      app.Cfg.Environment,
					Timeout:          app.Cfg.Timeout.String(),
					Retries:          app.Cfg.Retries,
					Human:            app.Cfg.Human,
					APIKeySource:     app.Cfg.APIKeySource,
					APIKeyConfigured: app.Cfg.APIKey != "",
					MockStateFile:    app.Cfg.MockStateFile,
					MockStateMode:    app.Cfg.MockStateMode,
				}
				return resolved, apiclient.Meta{}, nil
			})
		},
	}
}
