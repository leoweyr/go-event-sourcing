package idempotency


import "errors"


var ErrIdempotencyRecordNotFound error = errors.New("idempotency record not found")
