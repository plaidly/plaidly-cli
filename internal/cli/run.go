package cli

import (
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/plaidly/plaidly-cli/internal/apierror"
	"github.com/plaidly/plaidly-cli/internal/cliio"
	"github.com/plaidly/plaidly-cli/internal/exitcode"
)

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	root, app := NewRootCmd(stdin, stdout, stderr)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := root.ExecuteContext(ctx)
	if err == nil {
		return exitcode.Success
	}

	apiErr := classifyTopLevel(err)
	_ = cliio.WriteError(stdout, app.Cfg.Human, apiErr)
	return apiErr.ExitCode
}

func classifyTopLevel(err error) *apierror.Error {
	if ae, ok := apierror.As(err); ok {
		return ae
	}
	if ce := apierror.FromContextErr(err); ce != nil {
		return ce
	}
	return apierror.Usage(err.Error())
}
