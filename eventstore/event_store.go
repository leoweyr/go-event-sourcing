package eventstore

import (
	"context"

	"go.leoweyr.com/go-event-sourcing/v6/envelope"
)

// EventStore defines the persistence contract for reading and writing domain events to the event store.
type EventStore interface {
	// Insert persists all domain events from a single trace chain atomically.
	Insert(requestContext context.Context, envelopes []envelope.EventEnvelope) (err error)

	// GetByAggregateTypeAndAggregateIDOrderByAggregateVersionAsc retrieves all events for the given aggregate type and identifier, ordered by aggregate version ascending, returning ErrEventNotFound when no matching record exists.
	GetByAggregateTypeAndAggregateIDOrderByAggregateVersionAsc(requestContext context.Context, aggregateType string, aggregateID string) (envelopes []envelope.EventEnvelope, err error)

	// GetAggregateIDByEventID retrieves the aggregate identifier for the given event identifier, returning ErrEventNotFound when no matching record exists.
	GetAggregateIDByEventID(requestContext context.Context, eventID string) (aggregateID string, err error)
}
