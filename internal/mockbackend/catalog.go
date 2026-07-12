package mockbackend

import (
	"context"
	"sort"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

type ProductAdapter struct{ b *Backend }

func NewProductAdapter(b *Backend) ProductAdapter { return ProductAdapter{b} }

func (a ProductAdapter) Create(ctx context.Context, in apiclient.CreateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.createCatalogItem(ctx, "product", in)
}
func (a ProductAdapter) Get(ctx context.Context, id string) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.getCatalogItem(ctx, "product", id)
}
func (a ProductAdapter) Update(ctx context.Context, in apiclient.UpdateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.updateCatalogItem(ctx, "product", in)
}
func (a ProductAdapter) Delete(ctx context.Context, in apiclient.DeleteCatalogItemInput) (apiclient.Meta, error) {
	return a.b.deleteCatalogItem(ctx, "product", in)
}
func (a ProductAdapter) List(ctx context.Context, storeID string) ([]apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.listCatalogItems(ctx, "product", storeID)
}
func (a ProductAdapter) Publish(ctx context.Context, in apiclient.TransitionCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.transitionCatalogItem(ctx, "product", "product.publish", in, "published")
}
func (a ProductAdapter) Archive(ctx context.Context, in apiclient.TransitionCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.transitionCatalogItem(ctx, "product", "product.archive", in, "archived")
}

type PlanAdapter struct{ b *Backend }

func NewPlanAdapter(b *Backend) PlanAdapter { return PlanAdapter{b} }

func (a PlanAdapter) Create(ctx context.Context, in apiclient.CreateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.createCatalogItem(ctx, "plan", in)
}
func (a PlanAdapter) Get(ctx context.Context, id string) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.getCatalogItem(ctx, "plan", id)
}
func (a PlanAdapter) Update(ctx context.Context, in apiclient.UpdateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.updateCatalogItem(ctx, "plan", in)
}
func (a PlanAdapter) Delete(ctx context.Context, in apiclient.DeleteCatalogItemInput) (apiclient.Meta, error) {
	return a.b.deleteCatalogItem(ctx, "plan", in)
}
func (a PlanAdapter) List(ctx context.Context, storeID string) ([]apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.listCatalogItems(ctx, "plan", storeID)
}
func (a PlanAdapter) Publish(ctx context.Context, in apiclient.TransitionCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.transitionCatalogItem(ctx, "plan", "plan.publish", in, "published")
}
func (a PlanAdapter) Archive(ctx context.Context, in apiclient.TransitionCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	return a.b.transitionCatalogItem(ctx, "plan", "plan.archive", in, "archived")
}

func (b *Backend) catalogMap(kind string) map[string]*apiclient.CatalogItem {
	if kind == "plan" {
		return b.st.Plans
	}
	return b.st.Products
}

func (b *Backend) createCatalogItem(ctx context.Context, kind string, in apiclient.CreateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	item, err := withIdempotency(b, kind+".create", in.IdempotencyKey, in, func() (apiclient.CatalogItem, error) {
		if _, ok := b.st.Stores[in.StoreID]; !ok {
			return apiclient.CatalogItem{}, notFoundID("store", in.StoreID)
		}
		now := b.now().Format(rfc3339)
		id := kind + "_" + b.newID()
		it := apiclient.CatalogItem{
			ID:              id,
			StoreID:         in.StoreID,
			Kind:            kind,
			Name:            in.Name,
			Slug:            in.Slug,
			Description:     in.Description,
			FulfillmentType: in.FulfillmentType,
			Status:          "draft",
			Metadata:        in.Metadata,
			CreatedAt:       now,
			UpdatedAt:       now,
		}
		b.catalogMap(kind)[id] = &it
		return it, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &item, b.meta(), nil
}

func (b *Backend) getCatalogItem(ctx context.Context, kind, id string) (*apiclient.CatalogItem, apiclient.Meta, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	it, ok := b.catalogMap(kind)[id]
	if !ok {
		return nil, apiclient.Meta{}, notFoundID(kind, id)
	}
	out := *it
	return &out, b.meta(), nil
}

func (b *Backend) updateCatalogItem(ctx context.Context, kind string, in apiclient.UpdateCatalogItemInput) (*apiclient.CatalogItem, apiclient.Meta, error) {
	item, err := withIdempotency(b, kind+".update", in.IdempotencyKey, in, func() (apiclient.CatalogItem, error) {
		it, ok := b.catalogMap(kind)[in.ID]
		if !ok {
			return apiclient.CatalogItem{}, notFoundID(kind, in.ID)
		}
		if in.Name != nil {
			it.Name = *in.Name
		}
		if in.Slug != nil {
			it.Slug = *in.Slug
		}
		if in.Description != nil {
			it.Description = *in.Description
		}
		if in.FulfillmentType != nil {
			it.FulfillmentType = *in.FulfillmentType
		}
		if in.Metadata != nil {
			it.Metadata = in.Metadata
		}
		it.UpdatedAt = b.now().Format(rfc3339)
		return *it, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &item, b.meta(), nil
}

func (b *Backend) deleteCatalogItem(ctx context.Context, kind string, in apiclient.DeleteCatalogItemInput) (apiclient.Meta, error) {
	err := withIdempotencyVoid(b, kind+".delete", in.IdempotencyKey, in, func() error {
		m := b.catalogMap(kind)
		if _, ok := m[in.ID]; !ok {
			return notFoundID(kind, in.ID)
		}
		delete(m, in.ID)
		return nil
	})
	if err != nil {
		return apiclient.Meta{}, err
	}
	return b.meta(), nil
}

func (b *Backend) listCatalogItems(ctx context.Context, kind, storeID string) ([]apiclient.CatalogItem, apiclient.Meta, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]apiclient.CatalogItem, 0)
	for _, it := range b.catalogMap(kind) {
		if storeID != "" && it.StoreID != storeID {
			continue
		}
		out = append(out, *it)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, b.meta(), nil
}

func (b *Backend) transitionCatalogItem(ctx context.Context, kind, scope string, in apiclient.TransitionCatalogItemInput, targetStatus string) (*apiclient.CatalogItem, apiclient.Meta, error) {
	item, err := withIdempotency(b, scope, in.IdempotencyKey, in, func() (apiclient.CatalogItem, error) {
		it, ok := b.catalogMap(kind)[in.ID]
		if !ok {
			return apiclient.CatalogItem{}, notFoundID(kind, in.ID)
		}
		if it.Status == "archived" && targetStatus == "published" {
			return apiclient.CatalogItem{}, apierror.Conflict(kind + " is archived and cannot be published")
		}
		it.Status = targetStatus
		it.UpdatedAt = b.now().Format(rfc3339)
		return *it, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &item, b.meta(), nil
}
