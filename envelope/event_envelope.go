package envelope

import (
	"time"
)

// EventEnvelope represents a single domain event following the Event Envelope Protocol v1.
type EventEnvelope struct {
	EventId              string
	OccurredAt           time.Time
	AggregateType        string
	AggregateId          string
	EventType            string
	PayloadSchemaVersion int
	Payload              []byte
	AggregateVersion     int
	TraceId              string
	CausationId          string
}
