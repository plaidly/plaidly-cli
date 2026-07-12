package sdkbackend

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	plaidly "github.com/plaidly/plaidly-go"
	"github.com/plaidly/plaidly-go/generated/plaidlyapi"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

func slugify(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "item-" + uuid.New().String()[:8]
	}
	return out
}

func metadataPtr(m map[string]any) *map[string]interface{} {
	if m == nil {
		return nil
	}
	v := map[string]interface{}(m)
	return &v
}

type StoreBackend struct {
	client *plaidly.Client
	doer   Doer
}

func NewStoreBackend(client *plaidly.Client, doer Doer) StoreBackend {
	return StoreBackend{client: client, doer: doer}
}

func (s StoreBackend) Create(ctx context.Context, in apiclient.CreateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	slug := in.Slug
	if slug == "" {
		slug = slugify(in.Name)
	}
	body := plaidlyapi.CreateStoreRequest{Name: in.Name, Slug: slug, Metadata: metadataPtr(in.Metadata)}
	if in.Description != "" {
		d := in.Description
		body.Description = &d
	}
	var params *plaidlyapi.CreateStoreParams
	if in.IdempotencyKey != "" {
		params = &plaidlyapi.CreateStoreParams{IdempotencyKey: &in.IdempotencyKey}
	}
	resp, respBody, err := s.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return s.client.Raw().CreateStore(ctx, params, body)
	})
	return decodeStore(resp, respBody, err)
}

func (s StoreBackend) Get(ctx context.Context, id string) (*apiclient.Store, apiclient.Meta, error) {
	resp, respBody, err := s.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return s.client.Raw().GetStore(ctx, id)
	})
	return decodeStore(resp, respBody, err)
}

func (s StoreBackend) Update(ctx context.Context, in apiclient.UpdateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	body := plaidlyapi.PatchStoreRequest{Name: in.Name, Slug: in.Slug, Description: in.Description, Metadata: metadataPtr(in.Metadata)}
	resp, respBody, err := s.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return s.client.Raw().PatchStore(ctx, in.ID, body)
	})
	return decodeStore(resp, respBody, err)
}

func (s StoreBackend) Delete(ctx context.Context, in apiclient.DeleteStoreInput) (apiclient.Meta, error) {
	resp, respBody, err := s.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return s.client.Raw().DeleteStore(ctx, in.ID)
	})
	if err != nil {
		return apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return meta, mapResponseError(resp, respBody)
	}
	return meta, nil
}

func (s StoreBackend) List(ctx context.Context) ([]apiclient.Store, apiclient.Meta, error) {
	resp, respBody, err := s.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return s.client.Raw().ListStores(ctx, nil)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.StoreListResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	stores := make([]apiclient.Store, 0, len(out.Data))
	for i := range out.Data {
		stores = append(stores, *convertCatalogStore(&out.Data[i]))
	}
	return stores, meta, nil
}

func decodeStore(resp *http.Response, respBody []byte, err error) (*apiclient.Store, apiclient.Meta, error) {
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.CatalogStore
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return convertCatalogStore(&out), meta, nil
}

func convertCatalogStore(in *plaidlyapi.CatalogStore) *apiclient.Store {
	out := &apiclient.Store{
		ID:         in.Id,
		MerchantID: in.MerchantId,
		Name:       in.Name,
		Slug:       in.Slug,
		Metadata:   map[string]any(in.Metadata),
		CreatedAt:  in.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  in.UpdatedAt.Format(time.RFC3339),
	}
	if in.Description != nil {
		out.Description = *in.Description
	}
	return out
}

const (
	catalogKindProduct = "product"
	catalogKindPlan    = "plan"
)

type CatalogItemBackend struct {
	client *plaidly.Client
	doer   Doer
	kind   string
}

func NewCatalogItemBackend(client *plaidly.Client, doer Doer, kind string) CatalogItemBackend {
	return CatalogItemBackend{client: client, doer: doer, kind: kind}
}

func (c CatalogItemBackend) Create(ctx context.Context, in apiclient.CreateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	slug := in.Slug
	if slug == "" {
		slug = slugify(in.Name)
	}
	if c.kind == catalogKindPlan {
		body := plaidlyapi.CreatePlanRequest{Name: in.Name, Slug: slug, ProductId: in.StoreID, Metadata: metadataPtr(in.Metadata)}
		var params *plaidlyapi.CreatePlanParams
		if in.IdempotencyKey != "" {
			params = &plaidlyapi.CreatePlanParams{IdempotencyKey: &in.IdempotencyKey}
		}
		resp, respBody, err := c.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
			return c.client.Raw().CreatePlan(ctx, params, body)
		})
		return decodeCatalogPlan(resp, respBody, err)
	}
	body := plaidlyapi.CreateProductRequest{
		Name:            in.Name,
		Slug:            slug,
		StoreId:         in.StoreID,
		FulfillmentType: plaidlyapi.CreateProductRequestFulfillmentType(in.FulfillmentType),
		Metadata:        metadataPtr(in.Metadata),
	}
	if in.Description != "" {
		d := in.Description
		body.Description = &d
	}
	var params *plaidlyapi.CreateProductParams
	if in.IdempotencyKey != "" {
		params = &plaidlyapi.CreateProductParams{IdempotencyKey: &in.IdempotencyKey}
	}
	resp, respBody, err := c.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().CreateProduct(ctx, params, body)
	})
	return decodeCatalogProduct(resp, respBody, err)
}

func (c CatalogItemBackend) Get(ctx context.Context, id string) (*apiclient.CatalogItem, apiclient.Meta, error) {
	if c.kind == catalogKindPlan {
		resp, respBody, err := c.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
			return c.client.Raw().GetPlan(ctx, id)
		})
		return decodeCatalogPlan(resp, respBody, err)
	}
	resp, respBody, err := c.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().GetProduct(ctx, id)
	})
	return decodeCatalogProduct(resp, respBody, err)
}

func (c CatalogItemBackend) Update(ctx context.Context, in apiclient.UpdateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	if c.kind == catalogKindPlan {
		body := plaidlyapi.PatchPlanRequest{Name: in.Name, Slug: in.Slug, Metadata: metadataPtr(in.Metadata)}
		resp, respBody, err := c.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
			return c.client.Raw().PatchPlan(ctx, in.ID, body)
		})
		return decodeCatalogPlan(resp, respBody, err)
	}
	body := plaidlyapi.PatchProductRequest{Name: in.Name, Slug: in.Slug, Description: in.Description, Metadata: metadataPtr(in.Metadata)}
	if in.FulfillmentType != nil {
		ft := plaidlyapi.PatchProductRequestFulfillmentType(*in.FulfillmentType)
		body.FulfillmentType = &ft
	}
	resp, respBody, err := c.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().PatchProduct(ctx, in.ID, body)
	})
	return decodeCatalogProduct(resp, respBody, err)
}

func (c CatalogItemBackend) Delete(ctx context.Context, in apiclient.DeleteCatalogItemInput) (apiclient.Meta, error) {
	var resp *http.Response
	var respBody []byte
	var err error
	if c.kind == catalogKindPlan {
		resp, respBody, err = c.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
			return c.client.Raw().DeletePlan(ctx, in.ID)
		})
	} else {
		resp, respBody, err = c.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
			return c.client.Raw().DeleteProduct(ctx, in.ID)
		})
	}
	if err != nil {
		return apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return meta, mapResponseError(resp, respBody)
	}
	return meta, nil
}

func (c CatalogItemBackend) List(ctx context.Context, storeID string) ([]apiclient.CatalogItem, apiclient.Meta, error) {
	if c.kind == catalogKindPlan {
		var params *plaidlyapi.ListPlansParams
		if storeID != "" {
			params = &plaidlyapi.ListPlansParams{ProductId: &storeID}
		}
		resp, respBody, err := c.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
			return c.client.Raw().ListPlans(ctx, params)
		})
		if err != nil {
			return nil, apiclient.Meta{}, mapTransportErr(err)
		}
		meta := extractMeta(resp)
		if resp.StatusCode >= 400 {
			return nil, meta, mapResponseError(resp, respBody)
		}
		var out plaidlyapi.PlanListResponse
		if err := json.Unmarshal(respBody, &out); err != nil {
			return nil, meta, apiInternalDecodeErr(err)
		}
		items := make([]apiclient.CatalogItem, 0, len(out.Data))
		for i := range out.Data {
			items = append(items, *convertCatalogPlan(&out.Data[i]))
		}
		return items, meta, nil
	}
	var params *plaidlyapi.ListProductsParams
	if storeID != "" {
		params = &plaidlyapi.ListProductsParams{StoreId: &storeID}
	}
	resp, respBody, err := c.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().ListProducts(ctx, params)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.ProductListResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	items := make([]apiclient.CatalogItem, 0, len(out.Data))
	for i := range out.Data {
		items = append(items, *convertCatalogProduct(&out.Data[i]))
	}
	return items, meta, nil
}

func (c CatalogItemBackend) Publish(ctx context.Context, in apiclient.TransitionCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	if c.kind == catalogKindPlan {
		resp, respBody, err := c.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
			return c.client.Raw().PublishPlan(ctx, in.ID)
		})
		return decodeCatalogPlan(resp, respBody, err)
	}
	resp, respBody, err := c.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().PublishProduct(ctx, in.ID)
	})
	return decodeCatalogProduct(resp, respBody, err)
}

func (c CatalogItemBackend) Archive(ctx context.Context, in apiclient.TransitionCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	if c.kind == catalogKindPlan {
		resp, respBody, err := c.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
			return c.client.Raw().ArchivePlan(ctx, in.ID)
		})
		return decodeCatalogPlan(resp, respBody, err)
	}
	resp, respBody, err := c.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return c.client.Raw().ArchiveProduct(ctx, in.ID)
	})
	return decodeCatalogProduct(resp, respBody, err)
}

func decodeCatalogProduct(resp *http.Response, respBody []byte, err error) (*apiclient.CatalogItem, apiclient.Meta, error) {
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.CatalogProduct
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return convertCatalogProduct(&out), meta, nil
}

func decodeCatalogPlan(resp *http.Response, respBody []byte, err error) (*apiclient.CatalogItem, apiclient.Meta, error) {
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.CatalogPlan
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return convertCatalogPlan(&out), meta, nil
}

func convertCatalogProduct(in *plaidlyapi.CatalogProduct) *apiclient.CatalogItem {
	out := &apiclient.CatalogItem{
		ID:              in.Id,
		StoreID:         in.StoreId,
		Kind:            catalogKindProduct,
		Name:            in.Name,
		Slug:            in.Slug,
		FulfillmentType: string(in.FulfillmentType),
		Status:          string(in.Status),
		Metadata:        map[string]any(in.Metadata),
		CreatedAt:       in.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       in.UpdatedAt.Format(time.RFC3339),
	}
	if in.Description != nil {
		out.Description = *in.Description
	}
	return out
}

func convertCatalogPlan(in *plaidlyapi.CatalogPlan) *apiclient.CatalogItem {
	return &apiclient.CatalogItem{
		ID:        in.Id,
		StoreID:   in.ProductId,
		Kind:      catalogKindPlan,
		Name:      in.Name,
		Slug:      in.Slug,
		Status:    string(in.Status),
		Metadata:  map[string]any(in.Metadata),
		CreatedAt: in.CreatedAt.Format(time.RFC3339),
		UpdatedAt: in.UpdatedAt.Format(time.RFC3339),
	}
}

type PriceBackend struct {
	client *plaidly.Client
	doer   Doer
}

func NewPriceBackend(client *plaidly.Client, doer Doer) PriceBackend {
	return PriceBackend{client: client, doer: doer}
}

func (p PriceBackend) Create(ctx context.Context, in apiclient.CreatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	body := plaidlyapi.CreatePriceRequest{
		PlanId:          in.ProductID,
		AmountSubunits:  strconv.FormatInt(int64(math.Round(in.Amount)), 10),
		CurrencyOrToken: in.Currency,
	}
	if len(in.AcceptedAssets) > 0 {
		ids := identitiesFromAssets(in.AcceptedAssets)
		body.AllowedPaymentMethods = &ids
	}
	var params *plaidlyapi.CreatePriceParams
	if in.IdempotencyKey != "" {
		params = &plaidlyapi.CreatePriceParams{IdempotencyKey: &in.IdempotencyKey}
	}
	resp, respBody, err := p.doer.Do(ctx, in.IdempotencyKey != "", func(ctx context.Context) (*http.Response, error) {
		return p.client.Raw().CreatePrice(ctx, params, body)
	})
	return decodePrice(resp, respBody, err)
}

func (p PriceBackend) Get(ctx context.Context, id string) (*apiclient.Price, apiclient.Meta, error) {
	resp, respBody, err := p.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return p.client.Raw().GetPrice(ctx, id)
	})
	return decodePrice(resp, respBody, err)
}

func (p PriceBackend) Update(ctx context.Context, in apiclient.UpdatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	body := plaidlyapi.PatchPriceRequest{}
	if in.Amount != nil {
		s := strconv.FormatInt(int64(math.Round(*in.Amount)), 10)
		body.AmountSubunits = &s
	}
	if in.Currency != nil {
		body.CurrencyOrToken = in.Currency
	}
	if in.AcceptedAssets != nil {
		ids := identitiesFromAssets(in.AcceptedAssets)
		body.AllowedPaymentMethods = &ids
	}
	resp, respBody, err := p.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return p.client.Raw().PatchPrice(ctx, in.ID, body)
	})
	return decodePrice(resp, respBody, err)
}

func (p PriceBackend) Delete(ctx context.Context, in apiclient.DeletePriceInput) (apiclient.Meta, error) {
	resp, respBody, err := p.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return p.client.Raw().DeletePrice(ctx, in.ID)
	})
	if err != nil {
		return apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return meta, mapResponseError(resp, respBody)
	}
	return meta, nil
}

func (p PriceBackend) List(ctx context.Context, productID string) ([]apiclient.Price, apiclient.Meta, error) {
	var params *plaidlyapi.ListPricesParams
	if productID != "" {
		params = &plaidlyapi.ListPricesParams{PlanId: &productID}
	}
	resp, respBody, err := p.doer.Do(ctx, true, func(ctx context.Context) (*http.Response, error) {
		return p.client.Raw().ListPrices(ctx, params)
	})
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.PriceListResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	prices := make([]apiclient.Price, 0, len(out.Data))
	for i := range out.Data {
		prices = append(prices, *convertCatalogPrice(&out.Data[i]))
	}
	return prices, meta, nil
}

func (p PriceBackend) Publish(ctx context.Context, in apiclient.TransitionPriceInput) (*apiclient.Price, apiclient.Meta, error) {
	resp, respBody, err := p.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return p.client.Raw().PublishPrice(ctx, in.ID)
	})
	return decodePrice(resp, respBody, err)
}

func (p PriceBackend) Archive(ctx context.Context, in apiclient.TransitionPriceInput) (*apiclient.Price, apiclient.Meta, error) {
	resp, respBody, err := p.doer.Do(ctx, false, func(ctx context.Context) (*http.Response, error) {
		return p.client.Raw().ArchivePrice(ctx, in.ID)
	})
	return decodePrice(resp, respBody, err)
}

func decodePrice(resp *http.Response, respBody []byte, err error) (*apiclient.Price, apiclient.Meta, error) {
	if err != nil {
		return nil, apiclient.Meta{}, mapTransportErr(err)
	}
	meta := extractMeta(resp)
	if resp.StatusCode >= 400 {
		return nil, meta, mapResponseError(resp, respBody)
	}
	var out plaidlyapi.CatalogPrice
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, meta, apiInternalDecodeErr(err)
	}
	return convertCatalogPrice(&out), meta, nil
}

func convertCatalogPrice(in *plaidlyapi.CatalogPrice) *apiclient.Price {
	out := &apiclient.Price{
		ID:        in.Id,
		ProductID: in.PlanId,
		Currency:  in.CurrencyOrToken,
		Status:    string(in.Status),
		CreatedAt: in.CreatedAt.Format(time.RFC3339),
		UpdatedAt: in.UpdatedAt.Format(time.RFC3339),
	}
	if v, err := strconv.ParseFloat(in.AmountSubunits, 64); err == nil {
		out.Amount = v
	}
	if in.Sandbox {
		out.Availability = "sandbox"
	} else {
		out.Availability = "production"
	}
	if in.AllowedPaymentMethods != nil {
		out.AcceptedAssets = assetsFromIdentities(*in.AllowedPaymentMethods)
	}
	return out
}

func identitiesFromAssets(assets []apiclient.Asset) []string {
	out := make([]string, 0, len(assets))
	for _, a := range assets {
		out = append(out, fmt.Sprintf("%s:%s:%s", a.Chain, a.Network, a.Token))
	}
	return out
}

func assetsFromIdentities(ids []string) []apiclient.Asset {
	out := make([]apiclient.Asset, 0, len(ids))
	for _, id := range ids {
		parts := strings.SplitN(id, ":", 3)
		if len(parts) != 3 {
			continue
		}
		out = append(out, apiclient.Asset{Chain: parts[0], Network: parts[1], Token: parts[2]})
	}
	return out
}
