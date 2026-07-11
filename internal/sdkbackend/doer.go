package sdkbackend

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

type Doer struct {
	Retries int
}

func (d Doer) Do(ctx context.Context, idempotent bool, call func(ctx context.Context) (*http.Response, error)) (*http.Response, []byte, error) {
	attempts := 1
	if idempotent && d.Retries > 0 {
		attempts += d.Retries
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-time.After(time.Duration(i) * 300 * time.Millisecond):
			}
		}
		resp, err := call(ctx)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, nil, ctx.Err()
			}
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode >= 500 {
			lastErr = errors.New("server error")
			continue
		}
		return resp, body, nil
	}
	if lastErr != nil {
		return nil, nil, lastErr
	}
	return nil, nil, errors.New("plaidly-cli: request failed with no response")
}

func extractMeta(resp *http.Response) apiclient.Meta {
	if resp != nil {
		for _, h := range []string{"X-Request-Id", "X-Request-ID"} {
			if v := resp.Header.Get(h); v != "" {
				return apiclient.Meta{RequestID: v, RequestIDSource: "server"}
			}
		}
	}
	return apiclient.Meta{RequestID: uuid.New().String(), RequestIDSource: "client"}
}

type apiErrorBody struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}

func mapResponseError(resp *http.Response, body []byte) *apierror.Error {
	var eb apiErrorBody
	_ = json.Unmarshal(body, &eb)
	msg := eb.Message
	if msg == "" {
		msg = string(body)
	}
	return apierror.FromHTTPStatus(resp.StatusCode, msg)
}

func mapTransportErr(err error) *apierror.Error {
	if ce := apierror.FromContextErr(err); ce != nil {
		return ce
	}
	return apierror.Internal(err.Error())
}

func apiInternalDecodeErr(err error) *apierror.Error {
	return apierror.Internal("decode response: " + err.Error())
}
