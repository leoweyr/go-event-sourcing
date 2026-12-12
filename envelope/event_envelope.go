package envelope

import (
	"time"
)

// EventEnvelope represents a single domain event following the Event Envelope Protocol v1.
// Domain and DomainSequenceNumber are read-side persistence metadata populated by repositories when reading persisted events.
// DomainSequenceNumber carries the commit-safe, read-only monotonically increasing sequence number serving as a high-water mark for ordered event processing, maintained by a dedicated sequencer, distinct from the raw events table's concurrency-unsafe bigserial domain_sequence_number column allocated at INSERT time when the event is produced.
// Newly minted write-side envelopes leave Domain and DomainSequenceNumber at their zero values, and an INSERT into the events table must omit the database-generated bigserial domain_sequence_number column rather than persist the zero value or SQL NULL.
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
