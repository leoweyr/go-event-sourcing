package transaction

import (
	"go.leoweyr.com/go-event-sourcing/v3/eventstore"
	"go.leoweyr.com/go-event-sourcing/v3/idempotency"
)

// TransactionScope exposes the event store and idempotency ledger bound to a single unit-of-work transaction so a command can read and write them atomically.
type TransactionScope interface {
	// EventStore returns the event store bound to the active transaction.
	EventStore() eventstore.EventStore

	// IdempotencyLedger returns the idempotency ledger bound to the active transaction.
	IdempotencyLedger() idempotency.IdempotencyLedger
}
