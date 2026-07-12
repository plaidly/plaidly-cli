package mockbackend

import (
	"context"
	"sort"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

type StoreAdapter struct{ b *Backend }

func NewStoreAdapter(b *Backend) StoreAdapter { return StoreAdapter{b} }

func (a StoreAdapter) Create(ctx context.Context, in apiclient.CreateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	return a.b.createStore(ctx, in)
}

func (a StoreAdapter) Get(ctx context.Context, id string) (*apiclient.Store, apiclient.Meta, error) {
	return a.b.getStore(ctx, id)
}

func (a StoreAdapter) Update(ctx context.Context, in apiclient.UpdateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	return a.b.updateStore(ctx, in)
}

func (a StoreAdapter) Delete(ctx context.Context, in apiclient.DeleteStoreInput) (apiclient.Meta, error) {
	return a.b.deleteStore(ctx, in)
}

func (a StoreAdapter) List(ctx context.Context) ([]apiclient.Store, apiclient.Meta, error) {
	return a.b.listStores(ctx)
}

func (b *Backend) createStore(ctx context.Context, in apiclient.CreateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	s, err := withIdempotency(b, "store.create", in.IdempotencyKey, in, func() (apiclient.Store, error) {
		now := b.now().Format(rfc3339)
		id := "store_" + b.newID()
		store := apiclient.Store{
			ID:          id,
			MerchantID:  merchantIDOrSeed(b),
			Name:        in.Name,
			Slug:        in.Slug,
			Description: in.Description,
			DisplayName: in.DisplayName,
			Branding:    in.Branding,
			ReturnURL:   in.ReturnURL,
			Locale:      in.Locale,
			Metadata:    in.Metadata,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		b.st.Stores[id] = &store
		return store, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &s, b.meta(), nil
}

func (b *Backend) getStore(ctx context.Context, id string) (*apiclient.Store, apiclient.Meta, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	store, ok := b.st.Stores[id]
	if !ok {
		return nil, apiclient.Meta{}, notFoundID("store", id)
	}
	out := *store
	return &out, b.meta(), nil
}

func (b *Backend) updateStore(ctx context.Context, in apiclient.UpdateStoreInput) (*apiclient.Store, apiclient.Meta, error) {
	s, err := withIdempotency(b, "store.update", in.IdempotencyKey, in, func() (apiclient.Store, error) {
		store, ok := b.st.Stores[in.ID]
		if !ok {
			return apiclient.Store{}, notFoundID("store", in.ID)
		}
		if in.Name != nil {
			store.Name = *in.Name
		}
		if in.Slug != nil {
			store.Slug = *in.Slug
		}
		if in.Description != nil {
			store.Description = *in.Description
		}
		if in.DisplayName != nil {
			store.DisplayName = *in.DisplayName
		}
		if in.ReturnURL != nil {
			store.ReturnURL = *in.ReturnURL
		}
		if in.Locale != nil {
			store.Locale = *in.Locale
		}
		if in.Metadata != nil {
			store.Metadata = in.Metadata
		}
		if in.Branding != nil {
			store.Branding = in.Branding
		}
		store.UpdatedAt = b.now().Format(rfc3339)
		return *store, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &s, b.meta(), nil
}

func (b *Backend) deleteStore(ctx context.Context, in apiclient.DeleteStoreInput) (apiclient.Meta, error) {
	err := withIdempotencyVoid(b, "store.delete", in.IdempotencyKey, in, func() error {
		if _, ok := b.st.Stores[in.ID]; !ok {
			return notFoundID("store", in.ID)
		}
		delete(b.st.Stores, in.ID)
		return nil
	})
	if err != nil {
		return apiclient.Meta{}, err
	}
	return b.meta(), nil
}

func (b *Backend) listStores(ctx context.Context) ([]apiclient.Store, apiclient.Meta, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]apiclient.Store, 0, len(b.st.Stores))
	for _, s := range b.st.Stores {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, b.meta(), nil
}
