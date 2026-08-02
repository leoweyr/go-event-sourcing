package envelope

// EventFact is the contract a domain event payload must satisfy to be minted into an EventEnvelope.
type EventFact interface {
	// UniqueEventType returns the discriminator identifying the kind of fact.
	UniqueEventType() string

	// PayloadSchemaVersion returns the schema version of the serialized payload.
	PayloadSchemaVersion() int

	// Marshal encodes the fact into the byte payload carried by the envelope.
	Marshal() ([]byte, error)
}
