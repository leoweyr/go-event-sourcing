package transaction

import "context"

// UnitOfWork executes an application command within a single database transaction, retrying the command on optimistic lock conflict.
type UnitOfWork interface {
	// Execute runs the command inside one transaction and commits on success.
	// The command receives a transaction-bound scope and may be invoked multiple times when an optimistic lock conflict occurs.
	// Returns eventstore.ConcurrencyExhaustedError when the retry budget is exhausted without a successful commit.
	Execute(executionContext context.Context, command func(transactionScope TransactionScope) error) error
}
