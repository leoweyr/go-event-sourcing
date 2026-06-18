package eventstore

import "net/http"

// OptimisticLockConflictError signals that a concurrent write attempted to persist an event at an aggregate version already committed, indicating an optimistic lock violation.
// The unit of work absorbs this through savepoint retry, so it is not expected to reach the client and its conflict status is only a defense-in-depth mapping.
type OptimisticLockConflictError struct {
	AggregateType    string
	AggregateId      string
	AggregateVersion int
}

func (optimisticLockConflictError OptimisticLockConflictError) StatusCode() int {
	return http.StatusConflict
}

func (optimisticLockConflictError OptimisticLockConflictError) Message() string {
	return "VERSION_CONFLICT"
}

func (optimisticLockConflictError OptimisticLockConflictError) Details() map[string]string {
	return map[string]string{}
}

func (optimisticLockConflictError OptimisticLockConflictError) Error() string {
	return "the resource was concurrently modified by another request"
}
