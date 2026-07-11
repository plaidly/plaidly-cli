package cli

import (
	"encoding/json"

	"github.com/plaidly/plaidly-cli/internal/apierror"
)

func parseJSONMap(s string) (map[string]any, error) {
	if s == "" {
		return nil, nil
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, apierror.Usage("invalid JSON: " + err.Error())
	}
	return out, nil
}
