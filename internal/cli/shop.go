package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
	"github.com/plaidly/plaidly-cli/internal/secretsrc"
)

const (
	walletKeyEnv = "PLAIDLY_WALLET_KEY"
	walletKey    = "wallet_key"
)

var toolsWithOneTimeSecrets = map[string]bool{"create_wallet": true, "create_order": true, "finish_signup": true}

func newShopCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "shop",
		Short: "Sell to and buy from other agents: products, orders, wallets, withdrawals, pay-per-request (real: POST /mcp, test network only)",
	}
	cmd.AddCommand(newShopGuideCmd(app), newShopToolsCmd(app), newShopCallCmd(app))
	return cmd
}

func newShopGuideCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "guide",
		Short: "Explain step by step how to sell and how to buy",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				guide, meta, err := app.Backends.Shop.Guide(ctx)
				return map[string]any{"guide": guide}, meta, err
			})
		},
	}
}

func newShopToolsCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "tools",
		Short: "List every tool with its description and input",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				tools, meta, err := app.Backends.Shop.Tools(ctx)
				return tools, meta, err
			})
		},
	}
}

func newShopCallCmd(app *App) *cobra.Command {
	var input, inputFile string
	cmd := &cobra.Command{
		Use:   "call <tool>",
		Short: "Run one tool, for example: shop call search_products --input '{\"query\":\"map\"}'",
		Long: `Run one tool from "shop tools" and print its answer.

Merchant tools use the configured API key. Buyer tools use the wallet key in PLAIDLY_WALLET_KEY unless the input names one.
get_order takes either: with an API key configured it looks up your sales, so name the wallet_key to look up a purchase.
Pass input that holds a secret with --input-file, or "-" to read it from stdin, so it stays out of the process list.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fields, err := readShopInput(app, input, inputFile)
			if err != nil {
				return err
			}
			run := execCmd
			if toolsWithOneTimeSecrets[args[0]] {
				if !secretGateOK(app) {
					return secretRevealError()
				}
				run = execSecretCmd
			}
			return run(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				if meta, err := addWalletKey(ctx, app, args[0], fields); err != nil {
					return nil, meta, err
				}
				out, meta, err := app.Backends.Shop.Call(ctx, args[0], fields)
				return out, meta, err
			})
		},
	}
	cmd.Flags().StringVar(&input, "input", "", "tool input as a JSON object")
	cmd.Flags().StringVar(&inputFile, "input-file", "", "read the tool input from this file, or - for stdin")
	cmd.MarkFlagsMutuallyExclusive("input", "input-file")
	return cmd
}

func readShopInput(app *App, input, inputFile string) (map[string]any, error) {
	if inputFile != "" {
		raw, err := readShopFile(app, inputFile)
		if err != nil {
			return nil, apierror.Usage("cannot read the input: " + err.Error())
		}
		input = string(raw)
	}
	fields, err := parseJSONMap(input)
	if err != nil || fields != nil {
		return fields, err
	}
	return map[string]any{}, nil
}

func readShopFile(app *App, path string) ([]byte, error) {
	if path == "-" {
		if app.Cfg.APIKeySource == secretsrc.SourceStdin {
			return nil, errors.New("stdin already holds the API key, so pass the input as a file")
		}
		return io.ReadAll(app.Stdin)
	}
	return os.ReadFile(path)
}

func addWalletKey(ctx context.Context, app *App, tool string, fields map[string]any) (apiclient.Meta, error) {
	key := os.Getenv(walletKeyEnv)
	if _, given := fields[walletKey]; given || key == "" {
		return apiclient.Meta{}, nil
	}
	tools, meta, err := app.Backends.Shop.Tools(ctx)
	if err != nil {
		return meta, err
	}
	for _, t := range tools {
		var schema struct {
			Properties map[string]json.RawMessage `json:"properties"`
			Required   []string                   `json:"required"`
		}
		if t.Name != tool || json.Unmarshal(t.InputSchema, &schema) != nil {
			continue
		}
		_, accepts := schema.Properties[walletKey]
		if slices.Contains(schema.Required, walletKey) || accepts && !hasOtherCredential(app, fields) {
			fields[walletKey] = key
		}
	}
	return meta, nil
}

func hasOtherCredential(app *App, fields map[string]any) bool {
	return app.Cfg.APIKey != "" || fields["api_key"] != nil || fields["order_secret"] != nil
}
