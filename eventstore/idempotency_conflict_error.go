package eventstore

import "net/http"

// IdempotencyConflictError signals that an event with the given identifier has already been persisted, indicating an idempotency constraint violation.
type IdempotencyConflictError struct {
	EventId string
}

func (idempotencyConflictError IdempotencyConflictError) StatusCode() int {
	return http.StatusConflict
}

func (idempotencyConflictError IdempotencyConflictError) Message() string {
	return "IDEMPOTENCY_CONFLICT"
}

func (idempotencyConflictError IdempotencyConflictError) Details() map[string]string {
	return map[string]string{}
}

func (idempotencyConflictError IdempotencyConflictError) Error() string {
	return "the request has already been processed"
}
