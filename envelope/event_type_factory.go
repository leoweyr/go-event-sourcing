package envelope

// EventTypeFactory produces fully-qualified event types for a single bounded context following the domain notation contract.
type EventTypeFactory struct {
	domain string
}

// NewEventTypeFactory creates an EventTypeFactory bound to a single bounded context domain.
func NewEventTypeFactory(domain string) *EventTypeFactory {
	var eventTypeFactory *EventTypeFactory = &EventTypeFactory{
		domain: domain,
	}

	return eventTypeFactory
}

// Create composes an event type following the domain notation: domain.aggregateType.eventType.
func (eventTypeFactory *EventTypeFactory) Create(aggregateType string, eventType string) string {
	return eventTypeFactory.domain + "." + aggregateType + "." + eventType
}
