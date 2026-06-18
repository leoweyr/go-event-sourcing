package envelope

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// EventEnvelopeMinter stamps EventFacts into complete EventEnvelopes with trace and causation context.
type EventEnvelopeMinter struct{}

var sharedEventEnvelopeMinter *EventEnvelopeMinter = &EventEnvelopeMinter{}

// SharedEventEnvelopeMinter returns the shared EventEnvelopeMinter singleton.
func SharedEventEnvelopeMinter() *EventEnvelopeMinter {
	return sharedEventEnvelopeMinter
}

// Mint constructs a complete EventEnvelope from a domain fact, embedding the supplied trace and causation identifiers.
// An empty causationId signals chain root position, causing the envelope to self-reference as its own cause.
func (minter *EventEnvelopeMinter) Mint(
	originEventId string,
	aggregateId string,
	aggregateVersion int,
	traceId string,
	causationId string,
	fact EventFact,
) (EventEnvelope, error) {
	var payload []byte
	var marshalError error
	payload, marshalError = fact.Marshal()

	if marshalError != nil {
		return EventEnvelope{}, marshalError
	}

	var aggregateType string = strings.Split(fact.EventType(), ".")[1]

	var eventId string

	if causationId == "" {
		// The externally supplied origin identifier becomes the event id in the chain root, and self-causation satisfies the non-null storage constraint.
		eventId = originEventId
		causationId = eventId
	} else {
		eventId = uuid.New().String()
	}

	var envelope EventEnvelope = EventEnvelope{
		EventId:              eventId,
		OccurredAt:           time.Now().UTC(),
		AggregateType:        aggregateType,
		AggregateId:          aggregateId,
		EventType:            fact.EventType(),
		PayloadSchemaVersion: fact.PayloadSchemaVersion(),
		Payload:              payload,
		AggregateVersion:     aggregateVersion,
		TraceId:              traceId,
		CausationId:          causationId,
	}

	return envelope, nil
}
