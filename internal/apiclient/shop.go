package apiclient

import (
	"context"
	"encoding/json"
)

type ShopTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type ShopClient interface {
	Guide(ctx context.Context) (string, Meta, error)
	Tools(ctx context.Context) ([]ShopTool, Meta, error)
	Call(ctx context.Context, tool string, input map[string]any) (map[string]any, Meta, error)
}
