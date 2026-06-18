package aggregateroot

// AggregateNotFoundError signals that no events exist in the event store for the requested aggregate type and identifier.
type AggregateNotFoundError struct {
	AggregateType string
	AggregateId   string
}

func (e AggregateNotFoundError) Error() string {
	return e.AggregateType + " aggregate " + e.AggregateId + " not found in event store"
}
