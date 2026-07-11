package cli

import (
	"context"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

func newEventCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "event",
		Short: "Verify inbound webhook event signatures",
	}
	cmd.AddCommand(newEventVerifyCmd(app))
	return cmd
}

func newEventVerifyCmd(app *App) *cobra.Command {
	var payloadFile, signature string
	var secrets []string
	var toleranceSeconds int
	cmd := &cobra.Command{
		Use:   "verify",
		Short: "Verify a webhook payload's X-Plaidly-Signature (real: local HMAC verification, no network call)",
		RunE: func(cmd *cobra.Command, args []string) error {
			payload, err := readPayload(app, payloadFile)
			if err != nil {
				return err
			}
			return execCmd(cmd, app, "", func(ctx context.Context) (any, apiclient.Meta, error) {
				ev, meta, err := app.Backends.Event.Verify(ctx, apiclient.VerifyEventInput{
					Payload:          payload,
					Signature:        signature,
					Secrets:          secrets,
					ToleranceSeconds: toleranceSeconds,
				})
				if err != nil {
					return nil, meta, err
				}
				return ev, meta, nil
			})
		},
	}
	cmd.Flags().StringVar(&payloadFile, "payload-file", "", "path to the raw webhook payload (default: read from stdin)")
	cmd.Flags().StringVar(&signature, "signature", "", "value of the X-Plaidly-Signature header")
	cmd.Flags().StringSliceVar(&secrets, "secret", nil, "webhook signing secret(s), preferred order (repeat for key rotation windows)")
	cmd.Flags().IntVar(&toleranceSeconds, "tolerance-seconds", 300, "maximum signature age accepted")
	_ = cmd.MarkFlagRequired("signature")
	_ = cmd.MarkFlagRequired("secret")
	return cmd
}

func readPayload(app *App, path string) ([]byte, error) {
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, apierror.Usage("cannot read payload file: " + err.Error())
		}
		return data, nil
	}
	data, err := io.ReadAll(app.Stdin)
	if err != nil {
		return nil, apierror.Usage("cannot read payload from stdin: " + err.Error())
	}
	if len(data) == 0 {
		return nil, apierror.Usage("no payload supplied: pass --payload-file or pipe the payload on stdin")
	}
	return data, nil
}
