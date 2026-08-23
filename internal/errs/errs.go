package errs

import "errors"

var (
	ErrClosed      = errors.New("jitterbreaker: closed")
	ErrOpen        = errors.New("jitterbreaker: circuit open")
	ErrNotFound    = errors.New("jitterbreaker: not found")
	ErrInvalid     = errors.New("jitterbreaker: invalid")
	ErrProbeDenied = errors.New("jitterbreaker: half-open probe denied")
)
