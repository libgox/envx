package envx

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotSetError(t *testing.T) {
	err := NewNotSetError("APP_PORT")
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrNotSet))
	assert.Equal(t, "environment variable not set: APP_PORT", err.Error())

	var notSetErr *NotSetError
	require.True(t, errors.As(err, &notSetErr))
	assert.Equal(t, "APP_PORT", notSetErr.Key)
}
