package sdkbackend

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// RESTClient issues requests directly against plaidly-api's REST surface,
// bypassing plaidly-go entirely. It exists because plaidly-go's hand-written
// Client and its own generated low-level client (Raw()) have no methods at
// all for the endpoints this package wires (registration, credentials,
// webhook update/test, payment-method policy, catalog CRUD, checkout
// select, catalog discovery) — see DEPENDENCIES.md. APIKey may be empty:
// several of these endpoints (registration, checkout select, catalog
// discovery) are public and never send an X-API-Key header.
type RESTClient struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
	Doer    Doer
}

func NewRESTClient(baseURL, apiKey string, httpClient *http.Client, doer Doer) RESTClient {
	return RESTClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  apiKey,
		HTTP:    httpClient,
		Doer:    doer,
	}
}

// Call executes method+path with an optional JSON body and idempotency key,
// retrying via Doer on transient failures for idempotent-safe calls. The
// request is rebuilt fresh on every attempt (required for a safe retry: an
// *http.Request's body can only be sent once).
func (c RESTClient) Call(ctx context.Context, idempotent bool, method, path string, body any, idempotencyKey string) (*http.Response, []byte, error) {
	return c.Doer.Do(ctx, idempotent, func(ctx context.Context) (*http.Response, error) {
		req, err := c.newRequest(ctx, method, path, body, idempotencyKey)
		if err != nil {
			return nil, err
		}
		return c.HTTP.Do(req)
	})
}

func (c RESTClient) newRequest(ctx context.Context, method, path string, body any, idempotencyKey string) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.APIKey != "" {
		req.Header.Set("X-API-Key", c.APIKey)
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	return req, nil
}

// BuildQuery renders non-empty query parameters in a stable order.
func BuildQuery(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	v := url.Values{}
	for k, val := range params {
		if val != "" {
			v.Set(k, val)
		}
	}
	if len(v) == 0 {
		return ""
	}
	return "?" + v.Encode()
}

func FormatLimit(limit int64) string {
	if limit <= 0 {
		return ""
	}
	return strconv.FormatInt(limit, 10)
}

// decodeInto executes method+path and decodes a 2xx JSON body into a fresh
// *T, mapping non-2xx responses and transport errors via the shared
// apierror helpers in doer.go.
func decodeInto[T any](ctx context.Context, c RESTClient, idempotent bool, method, path string, body any, idempotencyKey string) (*T, apiclient.Meta, error) {
	resp, respBody, err := c.Call(ctx, idempotent, method, path, body, idempotencyKey)
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out T
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return &out, meta, nil
}

// callNoContent executes method+path and expects a 2xx with no body to
// decode (e.g. DELETE -> 204).
func callNoContent(ctx context.Context, c RESTClient, idempotent bool, method, path string, idempotencyKey string) (apiclient.Meta, error) {
	resp, respBody, err := c.Call(ctx, idempotent, method, path, nil, idempotencyKey)
	if err != nil {
		return apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return meta, mapResponseError(resp, respBody)
	}
	return meta, nil
}
