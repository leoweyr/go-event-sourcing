package eventstore

import (
	"context"

	"go.leoweyr.com/go-event-sourcing/v2/envelope"
)

// EventStore defines the persistence contract for reading and writing domain events to the event store.
type EventStore interface {
	// Insert persists all domain events from a single trace chain atomically.
	Insert(requestContext context.Context, envelopes []envelope.EventEnvelope) error

	// GetByAggregateTypeAndAggregateIDOrderByAggregateVersionAsc retrieves all events for the given aggregate type and identifier, ordered by aggregate version ascending.
	GetByAggregateTypeAndAggregateIDOrderByAggregateVersionAsc(requestContext context.Context, aggregateType string, aggregateID string) ([]envelope.EventEnvelope, error)

	// GetAggregateIDByEventID retrieves the aggregate identifier for the given event identifier, returning found false when no matching record exists.
	GetAggregateIDByEventID(requestContext context.Context, eventID string) (string, bool, error)
}
