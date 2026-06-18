package eventstore

import "net/http"

// concurrencyExhaustedRetryAfterSeconds advises clients how long to wait before retrying after sustained aggregate contention.
const concurrencyExhaustedRetryAfterSeconds int = 1

// ConcurrencyExhaustedError signals that the optimistic lock retry budget was exhausted before a write could be committed, indicating sustained concurrent contention on the aggregate.
type ConcurrencyExhaustedError struct {
	Attempts int
}

func (concurrencyExhaustedError ConcurrencyExhaustedError) StatusCode() int {
	return http.StatusServiceUnavailable
}

func (concurrencyExhaustedError ConcurrencyExhaustedError) Message() string {
	return "CONCURRENCY_EXHAUSTED"
}

func (concurrencyExhaustedError ConcurrencyExhaustedError) Details() map[string]string {
	return map[string]string{}
}

// RetryAfterSeconds reports the advisory delay before the client should retry the transiently failed write.
func (concurrencyExhaustedError ConcurrencyExhaustedError) RetryAfterSeconds() int {
	return concurrencyExhaustedRetryAfterSeconds
}

func (concurrencyExhaustedError ConcurrencyExhaustedError) Error() string {
	return "the write could not be committed after exhausting the optimistic lock retry budget"
}
