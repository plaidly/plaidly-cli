package mockbackend

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

type idemEntry struct {
	Fingerprint string          `json:"fingerprint"`
	Response    json.RawMessage `json:"response,omitempty"`
}

// state only needs to hold what's still mock-backed today: the merchant
// record `merchant update` mutates (no real update endpoint exists) and the
// discover command's fixed document. Every other resource group that used
// to live here (webhook, credentials, stores, products, plans, prices,
// payment policy, checkout select) is now real — see DEPENDENCIES.md.
type state struct {
	Merchant       *apiclient.Merchant  `json:"merchant"`
	IdempotencyLog map[string]idemEntry `json:"idempotency_log"`
}

func newEmptyState() *state {
	return &state{
		IdempotencyLog: map[string]idemEntry{},
	}
}

type Backend struct {
	mu    sync.Mutex
	st    *state
	path  string
	now   func() time.Time
	newID func() string
}

type Option func(*Backend)

func WithClock(fn func() time.Time) Option {
	return func(b *Backend) { b.now = fn }
}

func WithIDGen(fn func() string) Option {
	return func(b *Backend) { b.newID = fn }
}

func New(path string, opts ...Option) (*Backend, error) {
	b := &Backend{
		st:    newEmptyState(),
		path:  path,
		now:   func() time.Time { return time.Now().UTC() },
		newID: func() string { return uuid.New().String() },
	}
	for _, opt := range opts {
		opt(b)
	}
	if path != "" {
		if err := b.load(); err != nil {
			return nil, err
		}
	}
	if b.st.Merchant == nil {
		b.seed()
		if path != "" {
			b.persistLocked()
		}
	}
	return b, nil
}

func (b *Backend) load() error {
	data, err := os.ReadFile(b.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	st := newEmptyState()
	if err := json.Unmarshal(data, st); err != nil {
		return err
	}
	if st.IdempotencyLog == nil {
		st.IdempotencyLog = map[string]idemEntry{}
	}
	b.st = st
	return nil
}

func (b *Backend) persistLocked() {
	if b.path == "" {
		return
	}
	data, err := json.MarshalIndent(b.st, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(b.path), 0o700)
	_ = os.WriteFile(b.path, data, 0o600)
}

func fingerprint(payload any) string {
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func withIdempotency[T any](b *Backend, scope, key string, payload any, create func() (T, error)) (T, error) {
	var zero T
	b.mu.Lock()
	defer b.mu.Unlock()
	entryKey := scope + ":" + key
	if key != "" {
		if entry, ok := b.st.IdempotencyLog[entryKey]; ok {
			if entry.Fingerprint != fingerprint(payload) {
				return zero, apierror.Conflict("idempotency key already used with a different payload for " + scope)
			}
			var out T
			if err := json.Unmarshal(entry.Response, &out); err != nil {
				return zero, apierror.Internal("corrupt idempotency record")
			}
			return out, nil
		}
	}
	result, err := create()
	if err != nil {
		return zero, err
	}
	if key != "" {
		raw, _ := json.Marshal(result)
		b.st.IdempotencyLog[entryKey] = idemEntry{Fingerprint: fingerprint(payload), Response: raw}
	}
	b.persistLocked()
	return result, nil
}

func (b *Backend) meta() apiclient.Meta {
	return apiclient.Meta{RequestID: b.newID(), RequestIDSource: "client"}
}
