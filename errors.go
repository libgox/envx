package envx

import (
	"errors"
	"fmt"
)

// ErrNotSet indicates that an environment variable is not set.
var ErrNotSet = errors.New("environment variable not set")

// NotSetError is returned when an environment variable is not set.
type NotSetError struct {
	Key string
}

func (e *NotSetError) Error() string {
	return fmt.Sprintf("environment variable not set: %s", e.Key)
}

func (e *NotSetError) Unwrap() error {
	return ErrNotSet
}

// NewNotSetError creates a new *NotSetError for the given key.
func NewNotSetError(key string) error {
	return &NotSetError{Key: key}
}
