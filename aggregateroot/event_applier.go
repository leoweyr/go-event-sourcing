package aggregateroot

import "go.leoweyr.com/go-event-sourcing/v2/envelope"

// EventApplier is implemented by each concrete aggregate root to handle domain event state transitions.
type EventApplier interface {
	ApplyEvent(envelope envelope.EventEnvelope) error
}
