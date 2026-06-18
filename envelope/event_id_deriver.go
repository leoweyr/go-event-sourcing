package envelope

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"hash"

	"github.com/google/uuid"
)

// EventIdDeriver derives the deterministic origin event identifier of a command from its idempotency scope and key.
type EventIdDeriver struct {
	masterKey []byte
}

// frameScopeAndKey concatenates the scope and idempotency key under a length prefix, removing any boundary ambiguity between the two inputs.
func frameScopeAndKey(scope string, idempotencyKey string) []byte {
	var scopeBytes []byte = []byte(scope)
	var keyBytes []byte = []byte(idempotencyKey)

	var framed []byte = make([]byte, 0, 4+len(scopeBytes)+len(keyBytes))

	var scopeLength [4]byte
	binary.BigEndian.PutUint32(scopeLength[:], uint32(len(scopeBytes)))

	framed = append(framed, scopeLength[:]...)
	framed = append(framed, scopeBytes...)
	framed = append(framed, keyBytes...)

	return framed
}

// NewEventIdDeriver creates an EventIdDeriver keyed by the supplied root master key.
func NewEventIdDeriver(masterKey []byte) *EventIdDeriver {
	var eventIdDeriver *EventIdDeriver = &EventIdDeriver{
		masterKey: masterKey,
	}

	return eventIdDeriver
}

// Derive produces the origin event identifier as a deterministic, secret-keyed UUID version 8 over the idempotency scope and key.
// Identical scope and key always yield the same identifier, anchoring event-store-level idempotency, while the keyed digest hides any correlation between the client idempotency key and the stored event identifier.
// The derivation carries no time component, so the same scope and key map to the same identifier even after the idempotency ledger row is pruned. A post-window key reuse therefore re-collides with the retained origin event and is rejected with a 409 rather than duplicating the write, which is the accepted cost of permanent event-store-level deduplication. This trade deliberately favors the event store over client convenience: its append-only truth is permanent and a duplicated identity would be irreversible resource pollution, whereas a 409 is a transient, client-recoverable signal.
func (eventIdDeriver *EventIdDeriver) Derive(scope string, idempotencyKey string) string {
	var message []byte = frameScopeAndKey(scope, idempotencyKey)

	var messageAuthenticationCode hash.Hash = hmac.New(sha256.New, eventIdDeriver.masterKey)
	messageAuthenticationCode.Write(message)

	var digest []byte = messageAuthenticationCode.Sum(nil)

	var identifierBytes [16]byte
	copy(identifierBytes[:], digest[:16])

	// Stamp the RFC 9562 version 8 nibble and the RFC 4122 variant bits, classifying the value as a deterministic, custom-derived UUID rather than a random version 4.
	identifierBytes[6] = (identifierBytes[6] & 0x0f) | 0x80
	identifierBytes[8] = (identifierBytes[8] & 0x3f) | 0x80

	var derivedIdentifier uuid.UUID = uuid.UUID(identifierBytes)

	return derivedIdentifier.String()
}
