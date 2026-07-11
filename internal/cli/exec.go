package cli

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/spf13/cobra"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
	"github.com/plaidly/plaidly-cli/internal/cliio"
)

func addIdempotencyFlag(cmd *cobra.Command) *string {
	return cmd.Flags().String("idempotency-key", "", "idempotency key for this mutating request (auto-generated UUIDv4 if omitted)")
}

func withTimeout(ctx context.Context, app *App) (context.Context, context.CancelFunc) {
	if app.Cfg.Timeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, app.Cfg.Timeout)
}

func execCmd(cmd *cobra.Command, app *App, idempotencyKey string, fn func(ctx context.Context) (any, apiclient.Meta, error)) error {
	ctx, cancel := withTimeout(cmd.Context(), app)
	defer cancel()

	data, meta, err := fn(ctx)
	if err != nil {
		apiErr := apierror.Wrap(err)
		if apiErr.RequestID == "" {
			apiErr.RequestID = meta.RequestID
		}
		return apiErr
	}

	requestID := meta.RequestID
	if requestID == "" {
		requestID = uuid.New().String()
	}
	if werr := cliio.WriteSuccess(app.Stdout, app.Cfg.Human, requestID, idempotencyKey, data); werr != nil {
		return apierror.Internal(werr.Error())
	}
	return nil
}

func secretGateOK(app *App) bool {
	return !cliio.IsTerminalWriter(app.Stdout) || app.Cfg.RevealSecret
}

const secretGateWarning = "stdout is a terminal; refusing to print a one-time secret. Re-run with --reveal-secret to confirm, or redirect stdout to a file/pipe for non-interactive capture."

func secretRevealError() *apierror.Error {
	return apierror.New("SECRET_REVEAL_REQUIRED", secretGateWarning, 2, 0)
}

func execSecretCmd(cmd *cobra.Command, app *App, idempotencyKey string, fn func(ctx context.Context) (any, apiclient.Meta, error)) error {
	ctx, cancel := withTimeout(cmd.Context(), app)
	defer cancel()

	data, meta, err := fn(ctx)
	if err != nil {
		apiErr := apierror.Wrap(err)
		if apiErr.RequestID == "" {
			apiErr.RequestID = meta.RequestID
		}
		return apiErr
	}

	if !secretGateOK(app) {
		fmt.Fprintln(app.Stderr, secretGateWarning)
		apiErr := secretRevealError()
		apiErr.RequestID = meta.RequestID
		return apiErr
	}

	requestID := meta.RequestID
	if requestID == "" {
		requestID = uuid.New().String()
	}
	if werr := cliio.WriteSuccess(app.Stdout, app.Cfg.Human, requestID, idempotencyKey, data); werr != nil {
		return apierror.Internal(werr.Error())
	}
	return nil
}
