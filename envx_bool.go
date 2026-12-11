package envx

import (
	"strconv"
	"strings"
)

func parseBool(value string) (bool, error) {
	switch strings.ToLower(value) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, strconv.ErrSyntax
	}
}

// GetBool returns the boolean value of the environment variable, or an error if not set or invalid.
func GetBool(key string) (bool, error) {
	return getParsed(key, "bool", parseBool)
}

// GetBoolOr returns the boolean value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as a boolean, it returns an error.
func GetBoolOr(key string, defaultValue bool) (bool, error) {
	return getParsedOr(key, "bool", defaultValue, parseBool)
}

// MustGetBool returns the boolean value of the environment variable, panicking if not set or invalid.
func MustGetBool(key string) bool {
	return mustGetParsed(key, "bool", parseBool)
}

// MustGetBoolOr returns the boolean value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as a boolean.
func MustGetBoolOr(key string, defaultValue bool) bool {
	return mustGetParsedOr(key, "bool", defaultValue, parseBool)
}
