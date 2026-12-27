package idempotency

import (
	"context"
)

// IdempotencyLedger reserves command idempotency keys and validates request consistency on replay.
type IdempotencyLedger interface {
	// Insert persists an idempotency key and returns the affected row count (0 when a conflicting record already exists).
	Insert(requestContext context.Context, idempotencyKey string, scope string, requestFingerprint string, originEventID string) (rowsAffectedCount int64, err error)

	// GetRequestFingerprintAndOriginEventIDByIdempotencyKeyAndScope retrieves the request fingerprint and origin event identifier for the given idempotency key and scope, returning ErrIdempotencyRecordNotFound when no matching record exists.
	GetRequestFingerprintAndOriginEventIDByIdempotencyKeyAndScope(requestContext context.Context, idempotencyKey string, scope string) (requestFingerprint string, originEventID string, err error)
}
