package envx

import "strconv"

// GetInt returns the int value of the environment variable, or an error if not set or invalid.
func GetInt(key string) (int, error) {
	return getParsed(key, "int", strconv.Atoi)
}

// GetIntOr returns the int value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as an int, it returns an error.
func GetIntOr(key string, defaultValue int) (int, error) {
	return getParsedOr(key, "int", defaultValue, strconv.Atoi)
}

// MustGetInt returns the int value of the environment variable, panicking if not set or invalid.
func MustGetInt(key string) int {
	return mustGetParsed(key, "int", strconv.Atoi)
}

// MustGetIntOr returns the int value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as an int.
func MustGetIntOr(key string, defaultValue int) int {
	return mustGetParsedOr(key, "int", defaultValue, strconv.Atoi)
}
