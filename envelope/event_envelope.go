package envelope

import (
	"time"
)

// EventEnvelope represents a single domain event following the Event Envelope Protocol v1.
// Domain and DomainSequenceNumber are read-side persistence metadata: newly minted write-side envelopes leave them at their zero values, while repositories populate them when reading persisted events.
// An insert must omit a database-generated domain_sequence_number column rather than persist the zero value or SQL NULL.
type EventEnvelope struct {
	Domain               string
	DomainSequenceNumber int64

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
