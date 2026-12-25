package cli

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/plaidly/plaidly-cli/internal/apierror"
)

func parseJSONMap(s string) (map[string]any, error) {
	if s == "" {
		return nil, nil
	}
	var out map[string]any
	decoder := json.NewDecoder(strings.NewReader(s))
	decoder.UseNumber()
	if err := decoder.Decode(&out); err != nil {
		return nil, apierror.Usage("invalid JSON: " + err.Error())
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, apierror.Usage("invalid JSON: more than one value")
	}
	return out, nil
}
