package eventstore

import (
	"context"

	"go.leoweyr.com/go-event-sourcing/v4/envelope"
)

// EventStore defines the persistence contract for reading and writing domain events to the event store.
type EventStore interface {
	// GetMaximumDomainSequenceNumber returns the maximum persisted value of the domain_sequence_number column, or zero when the events table is empty.
	GetMaximumDomainSequenceNumber(requestContext context.Context) (int64, error)

	// GetByAggregateEventTypesFiltersAndDomainSequenceNumberGreaterThanAndDomainSequenceNumberLessThanEqualOrderByDomainSequenceNumberAsc retrieves events matching any aggregate-event filter condition.
	GetByAggregateEventTypesFiltersAndDomainSequenceNumberGreaterThanAndDomainSequenceNumberLessThanEqualOrderByDomainSequenceNumberAsc(
		executionContext context.Context,
		aggregateEventTypesFilters []AggregateEventTypesFilter,
		domainSequenceNumberLowerBoundExclusive int64,
		domainSequenceNumberUpperBoundInclusive int64,
		maximumResultCount int,
	) ([]envelope.EventEnvelope, error)

	// Insert persists all domain events from a single trace chain atomically.
	Insert(requestContext context.Context, envelopes []envelope.EventEnvelope) error

	// GetByAggregateTypeAndAggregateIDOrderByAggregateVersionAsc retrieves all events for the given aggregate type and identifier, ordered by aggregate version ascending.
	GetByAggregateTypeAndAggregateIDOrderByAggregateVersionAsc(requestContext context.Context, aggregateType string, aggregateID string) ([]envelope.EventEnvelope, error)

	// GetAggregateIDByEventID retrieves the aggregate identifier for the given event identifier, returning found false when no matching record exists.
	GetAggregateIDByEventID(requestContext context.Context, eventID string) (string, bool, error)
}
