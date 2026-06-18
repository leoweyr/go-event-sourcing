package idempotency

import (
	"context"
)

// IdempotencyLedger reserves command idempotency keys and validates request consistency on replay.
type IdempotencyLedger interface {
	// InsertRow inserts a row for the given idempotency key and scope, persisting the derived origin event identifier and reporting false when a conflicting row already exists.
	InsertRow(requestContext context.Context, idempotencyKey string, scope string, requestFingerprint string, originEventId string) (bool, error)

	// GetRequestFingerprintAndOriginEventIdentifierByKeyAndScope retrieves the request fingerprint and origin event identifier for the given idempotency key and scope, returning found false when no matching row exists.
	GetRequestFingerprintAndOriginEventIdentifierByKeyAndScope(requestContext context.Context, idempotencyKey string, scope string) (string, string, bool, error)
}
