package eventstore

import (
	"context"

	"go.leoweyr.com/go-event-sourcing/envelope"
)

// EventStore defines the persistence contract for reading and writing domain events to the event store.
type EventStore interface {
	// InsertEvents persists all domain events from a single trace chain atomically.
	InsertEvents(context context.Context, envelopes []envelope.EventEnvelope) error

	// GetEventsByAggregateTypeAndAggregateId retrieves all events for the given aggregate type and identifier, ordered by aggregate version ascending.
	GetEventsByAggregateTypeAndAggregateId(context context.Context, aggregateType string, aggregateId string) ([]envelope.EventEnvelope, error)

	// GetAggregateIdByEventId retrieves the aggregate identifier for the given event identifier, returning found false when no matching row exists.
	GetAggregateIdByEventId(context context.Context, eventId string) (string, bool, error)
}
