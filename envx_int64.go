package envx

import "strconv"

func parseInt64(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// GetInt64 returns the int64 value of the environment variable, or an error if not set or invalid.
func GetInt64(key string) (int64, error) {
	return getParsed(key, "int64", parseInt64)
}

// GetInt64Or returns the int64 value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as an int64, it returns an error.
func GetInt64Or(key string, defaultValue int64) (int64, error) {
	return getParsedOr(key, "int64", defaultValue, parseInt64)
}

// MustGetInt64 returns the int64 value of the environment variable, panicking if not set or invalid.
func MustGetInt64(key string) int64 {
	return mustGetParsed(key, "int64", parseInt64)
}

// MustGetInt64Or returns the int64 value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as an int64.
func MustGetInt64Or(key string, defaultValue int64) int64 {
	return mustGetParsedOr(key, "int64", defaultValue, parseInt64)
}
