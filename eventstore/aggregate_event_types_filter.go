package eventstore

// AggregateEventTypesFilter defines one aggregate type and its accepted event types as a single filter condition.
type AggregateEventTypesFilter struct {
	AggregateType string
	EventTypes    []string
}
