package cliio

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/plaidly/plaidly-cli/internal/apierror"
)

type Envelope struct {
	RequestID      string `json:"request_id"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	Data           any    `json:"data,omitempty"`
}

type ErrorBody struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"http_status,omitempty"`
	RequestID  string `json:"request_id,omitempty"`
}

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

func WriteSuccess(w io.Writer, human bool, requestID, idempotencyKey string, data any) error {
	env := Envelope{RequestID: requestID, IdempotencyKey: idempotencyKey, Data: data}
	if !human {
		return writeJSON(w, env)
	}
	return writeHuman(w, env)
}

func WriteError(w io.Writer, human bool, e *apierror.Error) error {
	env := ErrorEnvelope{Error: ErrorBody{
		Code:       e.Code,
		Message:    e.Message,
		HTTPStatus: e.HTTPStatus,
		RequestID:  e.RequestID,
	}}
	if !human {
		return writeJSON(w, env)
	}
	fmt.Fprintf(w, "error: %s: %s", e.Code, e.Message)
	if e.RequestID != "" {
		fmt.Fprintf(w, " (request_id=%s)", e.RequestID)
	}
	fmt.Fprintln(w)
	return nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func writeHuman(w io.Writer, env Envelope) error {
	fmt.Fprintf(w, "request_id: %s\n", env.RequestID)
	if env.IdempotencyKey != "" {
		fmt.Fprintf(w, "idempotency_key: %s\n", env.IdempotencyKey)
	}
	if env.Data == nil {
		return nil
	}
	raw, err := json.Marshal(env.Data)
	if err != nil {
		return err
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return err
	}
	switch v := generic.(type) {
	case []any:
		for i, item := range v {
			fmt.Fprintf(w, "[%d] %s\n", i, flattenLine(item))
		}
	default:
		for _, line := range flattenLines("", generic) {
			fmt.Fprintln(w, line)
		}
	}
	return nil
}

func flattenLine(v any) string {
	lines := flattenLines("", v)
	sort.Strings(lines)
	out := ""
	for i, l := range lines {
		if i > 0 {
			out += " "
		}
		out += l
	}
	return out
}

func flattenLines(prefix string, v any) []string {
	var lines []string
	switch val := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			lines = append(lines, flattenLines(key, val[k])...)
		}
	case []any:
		for i, item := range val {
			key := fmt.Sprintf("%s[%d]", prefix, i)
			lines = append(lines, flattenLines(key, item)...)
		}
	default:
		lines = append(lines, fmt.Sprintf("%s=%v", prefix, val))
	}
	return lines
}
