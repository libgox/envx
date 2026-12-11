package envx

import "strconv"

func parseInt8(s string) (int8, error) {
	v, err := strconv.ParseInt(s, 10, 8)
	return int8(v), err
}

// GetInt8 returns the int8 value of the environment variable, or an error if not set or invalid.
func GetInt8(key string) (int8, error) {
	return getParsed(key, "int8", parseInt8)
}

// GetInt8Or returns the int8 value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as an int8, it returns an error.
func GetInt8Or(key string, defaultValue int8) (int8, error) {
	return getParsedOr(key, "int8", defaultValue, parseInt8)
}

// MustGetInt8 returns the int8 value of the environment variable, panicking if not set or invalid.
func MustGetInt8(key string) int8 {
	return mustGetParsed(key, "int8", parseInt8)
}

// MustGetInt8Or returns the int8 value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as an int8.
func MustGetInt8Or(key string, defaultValue int8) int8 {
	return mustGetParsedOr(key, "int8", defaultValue, parseInt8)
}
