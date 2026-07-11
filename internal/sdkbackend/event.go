package sdkbackend

import (
	"context"
	"time"

	"github.com/google/uuid"
	plaidly "github.com/plaidly/plaidly-go"

	"github.com/plaidly/plaidly-cli/internal/apiclient"
	"github.com/plaidly/plaidly-cli/internal/apierror"
)

type EventVerifier struct{}

func NewEventVerifier() EventVerifier { return EventVerifier{} }

func (EventVerifier) Verify(ctx context.Context, in apiclient.VerifyEventInput) (*apiclient.Event, apiclient.Meta, error) {
	tolerance := time.Duration(in.ToleranceSeconds) * time.Second
	ev, err := plaidly.VerifyWebhookAny(in.Payload, in.Signature, in.Secrets, tolerance, time.Now())
	meta := apiclient.Meta{RequestID: uuid.New().String(), RequestIDSource: "client"}
	if err != nil {
		return nil, meta, apierror.Validation("webhook signature verification failed: " + err.Error())
	}
	return &apiclient.Event{
		EventType: ev.EventType,
		SessionID: ev.SessionID,
		Status:    ev.Status,
		Amount:    ev.Amount,
		Currency:  ev.Currency,
		Chain:     ev.Chain,
		Network:   ev.Network,
		Timestamp: ev.Timestamp,
	}, meta, nil
}
