package idempotency

import "net/http"

// IdempotencyFingerprintMismatchError signals that an idempotency key was reused with a request payload that differs from the original, indicating client misuse of the key.
type IdempotencyFingerprintMismatchError struct {
	IdempotencyKey string
}

func (idempotencyFingerprintMismatchError IdempotencyFingerprintMismatchError) StatusCode() int {
	return http.StatusUnprocessableEntity
}

func (idempotencyFingerprintMismatchError IdempotencyFingerprintMismatchError) Message() string {
	return "IDEMPOTENCY_KEY_REUSED"
}

func (idempotencyFingerprintMismatchError IdempotencyFingerprintMismatchError) Details() map[string]string {
	return map[string]string{}
}

func (idempotencyFingerprintMismatchError IdempotencyFingerprintMismatchError) Error() string {
	return "the idempotency key was reused with a different request payload"
}
