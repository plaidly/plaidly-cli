package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func newCheckoutCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "checkout",
		Short: "Create and manage payment checkouts (real: create, get, select)",
	}
	cmd.AddCommand(newCheckoutCreateCmd(app))
	cmd.AddCommand(newCheckoutGetCmd(app))
	cmd.AddCommand(newCheckoutSelectCmd(app))
	return cmd
}

func newCheckoutCreateCmd(app *App) *cobra.Command {
	var amount float64
	var expiresIn, chain, token, network, metadataJSON string
	var methodID int64
	var candidateChains, candidateTokens, candidateNetworks []string
	var candidateMethodIDs []int64
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a payment checkout (real: POST /v1/payment_sessions). Pass either a single --chain/--token/--network or a --candidate-* set, not both.",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		metadata, err := parseJSONMap(metadataJSON)
		if err != nil {
			return err
		}
		in := apiclient.CreateCheckoutInput{Amount: amount, ExpiresIn: expiresIn, Metadata: metadata}

		hasSingle := cmd.Flags().Changed("chain") || cmd.Flags().Changed("token") || cmd.Flags().Changed("network")
		hasCandidates := len(candidateChains) > 0
		switch {
		case hasSingle && hasCandidates:
			return apierror.Usage("checkout create accepts either --chain/--token/--network or --candidate-chain/--candidate-token/--candidate-network, not both")
		case hasCandidates:
			candidates := parseCheckoutMethods(candidateMethodIDs, candidateChains, candidateTokens, candidateNetworks)
			in.PaymentMethods = candidates
		default:
			in.PaymentMethod = &apiclient.CheckoutMethod{MethodID: methodID, Chain: chain, Token: token, Network: network}
		}

		key := cliio.ResolveIdempotencyKey(*idemFlag)
		in.IdempotencyKey = key
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			c, meta, err := app.Backends.Checkout.Create(ctx, in)
			if err != nil {
				return nil, meta, err
			}
			return c, meta, nil
		})
	}
	cmd.Flags().Float64Var(&amount, "amount", 0, "expected payment amount")
	cmd.Flags().StringVar(&expiresIn, "expires-in", "15m", "duration until the checkout expires, e.g. 15m")
	cmd.Flags().Int64Var(&methodID, "method-id", 0, "0 = crypto, 1 = fiat (single-method create only)")
	cmd.Flags().StringVar(&chain, "chain", "", "single payment chain, e.g. solana")
	cmd.Flags().StringVar(&token, "token", "", "single payment token, e.g. USDC")
	cmd.Flags().StringVar(&network, "network", "", "single payment network, e.g. mainnet")
	cmd.Flags().Int64SliceVar(&candidateMethodIDs, "candidate-method-id", nil, "candidate-set methodID(s), aligned by index with --candidate-chain/--candidate-token/--candidate-network (defaults to 0/crypto per entry if omitted)")
	cmd.Flags().StringSliceVar(&candidateChains, "candidate-chain", nil, "candidate-set chain(s) (up to 20); the server intersects this with merchant policy and returns a checkout intent for checkout select")
	cmd.Flags().StringSliceVar(&candidateTokens, "candidate-token", nil, "candidate-set token(s)")
	cmd.Flags().StringSliceVar(&candidateNetworks, "candidate-network", nil, "candidate-set network(s)")
	cmd.Flags().StringVar(&metadataJSON, "metadata", "", "arbitrary metadata as a JSON object")
	_ = cmd.MarkFlagRequired("amount")
	return cmd
}

func parseCheckoutMethods(methodIDs []int64, chains, tokens, networks []string) []apiclient.CheckoutMethod {
	n := len(chains)
	if len(tokens) < n {
		n = len(tokens)
	}
	if len(networks) < n {
		n = len(networks)
	}
	methods := make([]apiclient.CheckoutMethod, 0, n)
	for i := 0; i < n; i++ {
		var id int64
		if i < len(methodIDs) {
			id = methodIDs[i]
		}
		methods = append(methods, apiclient.CheckoutMethod{MethodID: id, Chain: chains[i], Token: tokens[i], Network: networks[i]})
	}
	return methods
}

func newCheckoutGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <checkout-id>",
		Short: "Fetch a checkout by ID (real: GET /v1/payment_sessions/{id})",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				c, meta, err := app.Backends.Checkout.Get(ctx, args[0])
				if err != nil {
					return nil, meta, err
				}
				return c, meta, nil
			})
		},
	}
}

func newCheckoutSelectCmd(app *App) *cobra.Command {
	var checkoutID, chain, token, network string
	var methodID int64
	cmd := &cobra.Command{
		Use:   "select",
		Short: "Select one payment method from a checkout intent's candidate set (real: POST /v1/payment_sessions/{id}/select_method). No auth required.",
	}
	idemFlag := addIdempotencyFlag(cmd)
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		key := cliio.ResolveIdempotencyKey(*idemFlag)
		return execCmd(cmd, app, key, func(ctx context.Context) (any, apiclient.Meta, error) {
			c, meta, err := app.Backends.Checkout.Select(ctx, apiclient.SelectCheckoutInput{
				IdempotencyKey: key,
				CheckoutID:     checkoutID,
				PaymentMethod:  apiclient.CheckoutMethod{MethodID: methodID, Chain: chain, Token: token, Network: network},
			})
			if err != nil {
				return nil, meta, err
			}
			return c, meta, nil
		})
	}
	cmd.Flags().StringVar(&checkoutID, "checkout-id", "", "checkout intent ID (session_id returned by checkout create with a candidate set)")
	cmd.Flags().Int64Var(&methodID, "method-id", 0, "0 = crypto, 1 = fiat")
	cmd.Flags().StringVar(&chain, "chain", "", "selected payment chain")
	cmd.Flags().StringVar(&token, "token", "", "selected payment token")
	cmd.Flags().StringVar(&network, "network", "", "selected payment network")
	_ = cmd.MarkFlagRequired("checkout-id")
	_ = cmd.MarkFlagRequired("chain")
	_ = cmd.MarkFlagRequired("token")
	_ = cmd.MarkFlagRequired("network")
	return cmd
}
