package secretsrc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/plaidly/plaidly-cli/internal/apierror"
)

const (
	SourceFile  = "file"
	SourceStdin = "stdin"
	SourceEnv   = "env"
	SourceNone  = ""
)

type Options struct {
	Stdin     io.Reader
	StdinFlag bool
	FilePath  string
	EnvValue  string
}

func Resolve(opts Options) (string, string, *apierror.Error) {
	if opts.FilePath != "" {
		key, err := readFromFile(opts.FilePath)
		if err != nil {
			return "", "", err
		}
		if key == "" {
			return "", "", apierror.Auth(fmt.Sprintf("api key file %q is empty", opts.FilePath))
		}
		return key, SourceFile, nil
	}
	if opts.StdinFlag {
		key, err := readFromStdin(opts.Stdin)
		if err != nil {
			return "", "", err
		}
		if key == "" {
			return "", "", apierror.Auth("no api key read from stdin")
		}
		return key, SourceStdin, nil
	}
	if opts.EnvValue != "" {
		return strings.TrimSpace(opts.EnvValue), SourceEnv, nil
	}
	return "", SourceNone, nil
}

func readFromFile(path string) (string, *apierror.Error) {
	info, statErr := os.Stat(path)
	if statErr != nil {
		return "", apierror.Usage(fmt.Sprintf("cannot read api key file %q: %v", path, statErr))
	}
	if runtime.GOOS != "windows" {
		if info.Mode().Perm()&0o077 != 0 {
			return "", apierror.Usage(fmt.Sprintf("api key file %q must not be readable by group or other (chmod 600)", path))
		}
	}
	data, readErr := os.ReadFile(path)
	if readErr != nil {
		return "", apierror.Usage(fmt.Sprintf("cannot read api key file %q: %v", path, readErr))
	}
	return strings.TrimSpace(string(data)), nil
}

func readFromStdin(r io.Reader) (string, *apierror.Error) {
	if r == nil {
		r = os.Stdin
	}
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", apierror.Usage(fmt.Sprintf("failed reading api key from stdin: %v", err))
		}
		return "", nil
	}
	return strings.TrimSpace(scanner.Text()), nil
}
