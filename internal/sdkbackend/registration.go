package sdkbackend

import (
	"context"
	"net/http"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
)

// RegistrationBackend implements RegistrationClient against the real,
// public (no-auth) endpoints: POST /v1/merchants/email-verification,
// POST /v1/merchants/email-verification/confirm, and
// POST /v1/merchants/registration-proof-of-work.
type RegistrationBackend struct {
	rc RESTClient
}

func NewRegistrationBackend(rc RESTClient) RegistrationBackend {
	return RegistrationBackend{rc: rc}
}

type requestEmailVerificationBody struct {
	Email           string `json:"email"`
	InvitationToken string `json:"invitation_token,omitempty"`
}

func (b RegistrationBackend) RequestEmailVerification(ctx context.Context, in apiclient.RequestEmailVerificationInput) (*apiclient.EmailVerificationChallenge, apiclient.Meta, error) {
	body := requestEmailVerificationBody{Email: in.Email, InvitationToken: in.InvitationToken}
	return decodeInto[apiclient.EmailVerificationChallenge](ctx, b.rc, in.IdempotencyKey != "", http.MethodPost, "/v1/merchants/email-verification", body, in.IdempotencyKey)
}

type confirmEmailVerificationBody struct {
	RegistrationIntentID string `json:"registration_intent_id"`
	Code                 string `json:"code"`
}

func (b RegistrationBackend) ConfirmEmailVerification(ctx context.Context, in apiclient.ConfirmEmailVerificationInput) (*apiclient.EmailVerificationConfirmation, apiclient.Meta, error) {
	body := confirmEmailVerificationBody{RegistrationIntentID: in.RegistrationIntentID, Code: in.Code}
	return decodeInto[apiclient.EmailVerificationConfirmation](ctx, b.rc, in.IdempotencyKey != "", http.MethodPost, "/v1/merchants/email-verification/confirm", body, in.IdempotencyKey)
}

type requestProofOfWorkBody struct {
	RegistrationIntentID string `json:"registration_intent_id"`
}

func (b RegistrationBackend) RequestProofOfWork(ctx context.Context, in apiclient.RequestProofOfWorkInput) (*apiclient.ProofOfWorkChallenge, apiclient.Meta, error) {
	body := requestProofOfWorkBody{RegistrationIntentID: in.RegistrationIntentID}
	return decodeInto[apiclient.ProofOfWorkChallenge](ctx, b.rc, in.IdempotencyKey != "", http.MethodPost, "/v1/merchants/registration-proof-of-work", body, in.IdempotencyKey)
}
