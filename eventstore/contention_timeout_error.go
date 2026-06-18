package eventstore

import "net/http"

// contentionTimeoutRetryAfterSeconds advises clients how long to wait before retrying after a contention-induced timeout.
const contentionTimeoutRetryAfterSeconds int = 1

// ContentionTimeoutError signals that a statement exceeded the transaction lock or statement time bound under concurrent contention, aborting the write before it could commit.
type ContentionTimeoutError struct{}

func (contentionTimeoutError ContentionTimeoutError) StatusCode() int {
	return http.StatusServiceUnavailable
}

func (contentionTimeoutError ContentionTimeoutError) Message() string {
	return "CONTENTION_TIMEOUT"
}

func (contentionTimeoutError ContentionTimeoutError) Details() map[string]string {
	return map[string]string{}
}

// RetryAfterSeconds reports the advisory delay before the client should retry the transiently failed write.
func (contentionTimeoutError ContentionTimeoutError) RetryAfterSeconds() int {
	return contentionTimeoutRetryAfterSeconds
}

func (contentionTimeoutError ContentionTimeoutError) Error() string {
	return "the write was aborted by a lock or statement timeout under contention"
}
