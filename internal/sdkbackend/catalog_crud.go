package sdkbackend

import (
	"context"
	"net/http"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// Store, Product, Plan, and Price all follow the identical REST shape
// (POST create, GET get, PATCH update, DELETE delete, GET list, POST
// publish, POST archive), differing only in path and payload/response
// types. These generics implement that shared mechanics once; each
// resource's file (store.go, product.go, plan.go, price.go) is just the
// path + type wiring on top.

func catalogCreate[T any](ctx context.Context, rc RESTClient, path string, body any, idempotencyKey string) (*T, apiclient.Meta, error) {
	return decodeInto[T](ctx, rc, idempotencyKey != "", http.MethodPost, path, body, idempotencyKey)
}

func catalogGet[T any](ctx context.Context, rc RESTClient, path string) (*T, apiclient.Meta, error) {
	return decodeInto[T](ctx, rc, true, http.MethodGet, path, nil, "")
}

func catalogPatch[T any](ctx context.Context, rc RESTClient, path string, body any, idempotencyKey string) (*T, apiclient.Meta, error) {
	return decodeInto[T](ctx, rc, idempotencyKey != "", http.MethodPatch, path, body, idempotencyKey)
}

func catalogDelete(ctx context.Context, rc RESTClient, path string, idempotencyKey string) (apiclient.Meta, error) {
	return callNoContent(ctx, rc, idempotencyKey != "", http.MethodDelete, path, idempotencyKey)
}

func catalogTransition[T any](ctx context.Context, rc RESTClient, path string, idempotencyKey string) (*T, apiclient.Meta, error) {
	return decodeInto[T](ctx, rc, idempotencyKey != "", http.MethodPost, path, nil, idempotencyKey)
}

func catalogList[T any](ctx context.Context, rc RESTClient, basePath string, in apiclient.CatalogListInput, extra map[string]string) (*T, apiclient.Meta, error) {
	q := map[string]string{
		"status": in.Status,
		"cursor": in.Cursor,
		"limit":  FormatLimit(in.Limit),
	}
	for k, v := range extra {
		q[k] = v
	}
	return decodeInto[T](ctx, rc, true, http.MethodGet, basePath+BuildQuery(q), nil, "")
}
