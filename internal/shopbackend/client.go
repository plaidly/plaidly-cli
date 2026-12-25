package shopbackend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
	"github.com/plaidly/plaidly-cli/internal/exitcode"
	"github.com/plaidly/plaidly-cli/internal/sdkbackend"
)

const (
	codeInvalidParams = -32602
	idempotencyKey    = "idempotency_key"
)

type Client struct {
	endpoint string
	apiKey   string
	http     *http.Client
	doer     sdkbackend.Doer
}

func New(baseURL, apiKey string, httpClient *http.Client, doer sdkbackend.Doer) *Client {
	return &Client{endpoint: strings.TrimRight(baseURL, "/") + "/mcp", apiKey: apiKey, http: httpClient, doer: doer}
}

func (c *Client) Guide(ctx context.Context) (string, apiclient.Meta, error) {
	var out struct {
		Instructions string `json:"instructions"`
	}
	meta, err := c.rpc(ctx, true, "initialize", map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "plaidly-cli", "version": "1"},
	}, &out)
	return out.Instructions, meta, err
}

func (c *Client) Tools(ctx context.Context) ([]apiclient.ShopTool, apiclient.Meta, error) {
	var out struct {
		Tools []apiclient.ShopTool `json:"tools"`
	}
	meta, err := c.rpc(ctx, true, "tools/list", map[string]any{}, &out)
	return out.Tools, meta, err
}

func (c *Client) Call(ctx context.Context, tool string, input map[string]any) (map[string]any, apiclient.Meta, error) {
	if input == nil {
		input = map[string]any{}
	}
	var result struct {
		IsError bool `json:"isError"`
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	key, _ := input[idempotencyKey].(string)
	meta, err := c.rpc(ctx, key != "", "tools/call", map[string]any{"name": tool, "arguments": input}, &result)
	if err != nil {
		return nil, meta, err
	}
	if len(result.Content) == 0 {
		return nil, meta, apierror.Internal("the tool returned nothing")
	}
	text := result.Content[0].Text
	if result.IsError {
		return nil, meta, refused(text)
	}
	out := map[string]any{}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	if err := decoder.Decode(&out); err != nil {
		return nil, meta, apierror.Internal("the tool answer is not a JSON object")
	}
	return out, meta, nil
}

func (c *Client) rpc(ctx context.Context, retry bool, method string, params, out any) (apiclient.Meta, error) {
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		return apiclient.Meta{}, apierror.Usage("the input cannot be sent: " + err.Error())
	}
	resp, raw, err := c.doer.Do(ctx, retry, func(ctx context.Context) (*http.Response, error) {
		return c.post(ctx, body)
	})
	if err != nil {
		if ctx.Err() != nil {
			return apiclient.Meta{}, ctx.Err()
		}
		return apiclient.Meta{}, apierror.Internal("the server could not answer: " + err.Error())
	}
	meta := apiclient.Meta{RequestID: resp.Header.Get("X-Request-ID")}
	if resp.StatusCode != http.StatusOK {
		return meta, apierror.FromHTTPStatus(resp.StatusCode, fmt.Sprintf("the server answered %d", resp.StatusCode))
	}
	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return meta, apierror.Internal("the server answer is not readable")
	}
	if envelope.Error != nil {
		if envelope.Error.Code == codeInvalidParams {
			return meta, refused(envelope.Error.Message)
		}
		return meta, apierror.Internal(envelope.Error.Message)
	}
	if err := json.Unmarshal(envelope.Result, out); err != nil {
		return meta, apierror.Internal("the server answer is not readable")
	}
	return meta, nil
}

func (c *Client) post(ctx context.Context, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("User-Agent", "plaidly-cli")
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	return c.http.Do(req)
}

func refused(reason string) error {
	return apierror.New("TOOL_REFUSED", reason, exitcode.Validation, 0)
}
