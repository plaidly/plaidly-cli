package cli

import (
	"io"

	"github.com/spf13/cobra"
)

func NewRootCmd(stdin io.Reader, stdout, stderr io.Writer) (*cobra.Command, *App) {
	app := &App{Stdin: stdin, Stdout: stdout, Stderr: stderr}

	root := &cobra.Command{
		Use:           "plaidly-cli",
		Short:         "Non-interactive Plaidly CLI for agent-driven merchant commerce",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	fs := addGlobalFlags(root)
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		return buildApp(cmd, app, fs)
	}

	root.AddCommand(newDiscoverCmd(app))
	root.AddCommand(newMerchantCmd(app))
	root.AddCommand(newWebhookCmd(app))
	root.AddCommand(newCredentialsCmd(app))
	root.AddCommand(newStoreCmd(app))
	root.AddCommand(newProductCmd(app))
	root.AddCommand(newPlanCmd(app))
	root.AddCommand(newPriceCmd(app))
	root.AddCommand(newCatalogCmd(app))
	root.AddCommand(newPaymentMethodCmd(app))
	root.AddCommand(newCheckoutCmd(app))
	root.AddCommand(newWalletCmd(app))
	root.AddCommand(newEventCmd(app))
	root.AddCommand(newConfigCmd(app))

	return root, app
}
