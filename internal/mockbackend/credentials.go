package mockbackend

import (
	"context"
	"sort"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

type CredentialsAdapter struct{ b *Backend }

func NewCredentialsAdapter(b *Backend) CredentialsAdapter { return CredentialsAdapter{b} }

func (a CredentialsAdapter) Rotate(ctx context.Context, in apiclient.RotateCredentialInput) (*apiclient.RotatedCredential, apiclient.Meta, error) {
	return a.b.rotateCredential(ctx, in)
}

func (a CredentialsAdapter) Revoke(ctx context.Context, in apiclient.RevokeCredentialInput) (*apiclient.Credential, apiclient.Meta, error) {
	return a.b.revokeCredential(ctx, in)
}

func (a CredentialsAdapter) List(ctx context.Context) ([]apiclient.Credential, apiclient.Meta, error) {
	return a.b.listCredentials(ctx)
}

func (b *Backend) rotateCredential(ctx context.Context, in apiclient.RotateCredentialInput) (*apiclient.RotatedCredential, apiclient.Meta, error) {
	rc, err := withIdempotency(b, "credentials.rotate", in.IdempotencyKey, in, func() (apiclient.RotatedCredential, error) {
		if in.Type != "api_key" && in.Type != "webhook_secret" {
			return apiclient.RotatedCredential{}, apierror.Validation("type must be api_key or webhook_secret")
		}
		now := b.now().Format(rfc3339)
		id := "cred_" + b.newID()
		cred := apiclient.Credential{
			ID:        id,
			Type:      in.Type,
			CreatedAt: now,
			RotatedAt: strPtr(now),
		}
		b.st.Credentials[id] = &cred
		secret := "sk_sandbox_" + b.newID()
		if in.Type == "webhook_secret" {
			secret = "whsec_" + b.newID()
		}
		return apiclient.RotatedCredential{Credential: cred, Secret: secret}, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &rc, b.meta(), nil
}

func (b *Backend) revokeCredential(ctx context.Context, in apiclient.RevokeCredentialInput) (*apiclient.Credential, apiclient.Meta, error) {
	cred, err := withIdempotency(b, "credentials.revoke", in.IdempotencyKey, in, func() (apiclient.Credential, error) {
		existing, ok := b.st.Credentials[in.ID]
		if !ok {
			return apiclient.Credential{}, notFoundID("credential", in.ID)
		}
		existing.RevokedAt = strPtr(b.now().Format(rfc3339))
		return *existing, nil
	})
	if err != nil {
		return nil, apiclient.Meta{}, err
	}
	return &cred, b.meta(), nil
}

func (b *Backend) listCredentials(ctx context.Context) ([]apiclient.Credential, apiclient.Meta, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]apiclient.Credential, 0, len(b.st.Credentials))
	for _, c := range b.st.Credentials {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, b.meta(), nil
}

func strPtr(s string) *string { return &s }
