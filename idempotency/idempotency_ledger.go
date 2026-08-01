package idempotency

import (
	"context"
)

// IdempotencyLedger reserves command idempotency keys and validates request consistency on replay.
type IdempotencyLedger interface {
	// Insert persists an idempotency key and reports false when a conflicting record already exists.
	Insert(requestContext context.Context, idempotencyKey string, scope string, requestFingerprint string, originEventID string) (bool, error)

	// GetRequestFingerprintAndOriginEventIDByIdempotencyKeyAndScope retrieves the request fingerprint and origin event identifier for the given idempotency key and scope, returning found false when no matching record exists.
	GetRequestFingerprintAndOriginEventIDByIdempotencyKeyAndScope(requestContext context.Context, idempotencyKey string, scope string) (string, string, bool, error)
}
