package envelope

// EventFact is the contract a domain event payload must satisfy to be minted into an EventEnvelope.
type EventFact interface {
	// EventType returns the discriminator identifying the kind of fact.
	EventType() string

	// PayloadSchemaVersion returns the schema version of the serialized payload.
	PayloadSchemaVersion() int

	// Marshal encodes the fact into the byte payload carried by the envelope.
	Marshal() ([]byte, error)
}
