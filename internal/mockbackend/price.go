package mockbackend

import (
	"context"
	"sort"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

type PriceAdapter struct{ b *Backend }

func NewPriceAdapter(b *Backend) PriceAdapter { return PriceAdapter{b} }

func (a PriceAdapter) Create(ctx context.Context, in apiclient.CreatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	return a.b.createPrice(ctx, in)
}
func (a PriceAdapter) Get(ctx context.Context, id string) (*apiclient.Price, apiclient.Meta, error) {
	return a.b.getPrice(ctx, id)
}
func (a PriceAdapter) Update(ctx context.Context, in apiclient.UpdatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	return a.b.updatePrice(ctx, in)
}
func (a PriceAdapter) Delete(ctx context.Context, in apiclient.DeletePriceInput) (apiclient.Meta, error) {
	return a.b.deletePrice(ctx, in)
}
func (a PriceAdapter) List(ctx context.Context, productID string) ([]apiclient.Price, apiclient.Meta, error) {
	return a.b.listPrices(ctx, productID)
}
func (a PriceAdapter) Publish(ctx context.Context, in apiclient.TransitionPriceInput) (*apiclient.Price, apiclient.Meta, error) {
	return a.b.transitionPrice(ctx, "price.publish", in, "published")
}
func (a PriceAdapter) Archive(ctx context.Context, in apiclient.TransitionPriceInput) (*apiclient.Price, apiclient.Meta, error) {
	return a.b.transitionPrice(ctx, "price.archive", in, "archived")
}

func (b *Backend) createPrice(ctx context.Context, in apiclient.CreatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	p, err := withIdempotency(b, "price.create", in.IdempotencyKey, in, func() (apiclient.Price, error) {
		now := b.now().Format(rfc3339)
		id := "price_" + b.newID()
		availability := in.Availability
		if availability == "" {
			availability = "sandbox"
		}
		price := apiclient.Price{
			ID:             id,
			ProductID:      in.ProductID,
			Amount:         in.Amount,
			Currency:       in.Currency,
			Duration:       in.Duration,
			AcceptedAssets: in.AcceptedAssets,
			Availability:   availability,
			Status:         "draft",
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		b.st.Prices[id] = &price
		return price, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &p, b.meta(), nil
}

func (b *Backend) getPrice(ctx context.Context, id string) (*apiclient.Price, apiclient.Meta, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	p, ok := b.st.Prices[id]
	if !ok {
		return nil, apiclient.Meta{}, notFoundID("price", id)
	}
	out := *p
	return &out, b.meta(), nil
}

func (b *Backend) updatePrice(ctx context.Context, in apiclient.UpdatePriceInput) (*apiclient.Price, apiclient.Meta, error) {
	p, err := withIdempotency(b, "price.update", in.IdempotencyKey, in, func() (apiclient.Price, error) {
		price, ok := b.st.Prices[in.ID]
		if !ok {
			return apiclient.Price{}, notFoundID("price", in.ID)
		}
		if in.Amount != nil {
			price.Amount = *in.Amount
		}
		if in.Currency != nil {
			price.Currency = *in.Currency
		}
		if in.Duration != nil {
			price.Duration = *in.Duration
		}
		if in.AcceptedAssets != nil {
			price.AcceptedAssets = in.AcceptedAssets
		}
		if in.Availability != nil {
			price.Availability = *in.Availability
		}
		price.UpdatedAt = b.now().Format(rfc3339)
		return *price, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &p, b.meta(), nil
}

func (b *Backend) deletePrice(ctx context.Context, in apiclient.DeletePriceInput) (apiclient.Meta, error) {
	err := withIdempotencyVoid(b, "price.delete", in.IdempotencyKey, in, func() error {
		if _, ok := b.st.Prices[in.ID]; !ok {
			return notFoundID("price", in.ID)
		}
		delete(b.st.Prices, in.ID)
		return nil
	})
	if err != nil {
		return apiclient.Meta{}, err
	}
	return b.meta(), nil
}

func (b *Backend) listPrices(ctx context.Context, productID string) ([]apiclient.Price, apiclient.Meta, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]apiclient.Price, 0)
	for _, p := range b.st.Prices {
		if productID != "" && p.ProductID != productID {
			continue
		}
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, b.meta(), nil
}

func (b *Backend) transitionPrice(ctx context.Context, scope string, in apiclient.TransitionPriceInput, targetStatus string) (*apiclient.Price, apiclient.Meta, error) {
	p, err := withIdempotency(b, scope, in.IdempotencyKey, in, func() (apiclient.Price, error) {
		price, ok := b.st.Prices[in.ID]
		if !ok {
			return apiclient.Price{}, notFoundID("price", in.ID)
		}
		if price.Status == "archived" && targetStatus == "published" {
			return apiclient.Price{}, apierror.Conflict("price is archived and cannot be published")
		}
		price.Status = targetStatus
		price.UpdatedAt = b.now().Format(rfc3339)
		return *price, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &p, b.meta(), nil
}
