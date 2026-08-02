package eventsourcing

import (
	"github.com/google/uuid"

	"go.leoweyr.com/go-event-sourcing/v4/envelope"
)

// TraceChain threads a causal sequence of event envelopes following the Event Envelope Protocol v1 and accumulates the produced envelopes for atomic batch delivery.
type TraceChain struct {
	traceId       string
	lastEventId   string
	events        []envelope.EventEnvelope
	originEventId string
}

// NewOriginChain creates a TraceChain that begins a brand-new causal flow with a backend-generated trace identifier and an externally supplied origin event identifier.
func NewOriginChain(originEventId string) *TraceChain {
	var traceChain *TraceChain = &TraceChain{
		traceId:       uuid.New().String(),
		lastEventId:   "",
		events:        []envelope.EventEnvelope{},
		originEventId: originEventId,
	}

	return traceChain
}

// NewReactiveChain creates a TraceChain that continues the causal flow of an upstream event.
func NewReactiveChain(upstream envelope.EventEnvelope) *TraceChain {
	var traceChain *TraceChain = &TraceChain{
		traceId:       upstream.TraceId,
		lastEventId:   upstream.EventId,
		events:        []envelope.EventEnvelope{},
		originEventId: "",
	}

	return traceChain
}

// TraceId returns the trace identifier shared across all events in this causal flow.
func (traceChain *TraceChain) TraceId() string {
	return traceChain.traceId
}

// OriginEventId returns the externally supplied identifier assigned to the chain's origin event.
func (traceChain *TraceChain) OriginEventId() string {
	return traceChain.originEventId
}

// LastEventId returns the identifier of the most recently collected event, used as the causation cursor for the next envelope.
func (traceChain *TraceChain) LastEventId() string {
	return traceChain.lastEventId
}

// Append adds an already-minted envelope to the chain and advances the causation cursor.
func (traceChain *TraceChain) Append(envelope envelope.EventEnvelope) {
	traceChain.lastEventId = envelope.EventId
	traceChain.events = append(traceChain.events, envelope)
}

// PullEvents drains and returns all envelopes accumulated since the chain was created or last drained.
func (traceChain *TraceChain) PullEvents() []envelope.EventEnvelope {
	var events []envelope.EventEnvelope = traceChain.events
	traceChain.events = []envelope.EventEnvelope{}

	return events
}
