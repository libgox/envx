package envx

import "strconv"

func parseUint64(s string) (uint64, error) {
	return strconv.ParseUint(s, 10, 64)
}

// GetUint64 returns the uint64 value of the environment variable, or an error if not set or invalid.
func GetUint64(key string) (uint64, error) {
	return getParsed(key, "uint64", parseUint64)
}

// GetUint64Or returns the uint64 value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as a uint64, it returns an error.
func GetUint64Or(key string, defaultValue uint64) (uint64, error) {
	return getParsedOr(key, "uint64", defaultValue, parseUint64)
}

// MustGetUint64 returns the uint64 value of the environment variable, panicking if not set or invalid.
func MustGetUint64(key string) uint64 {
	return mustGetParsed(key, "uint64", parseUint64)
}

// MustGetUint64Or returns the uint64 value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as a uint64.
func MustGetUint64Or(key string, defaultValue uint64) uint64 {
	return mustGetParsedOr(key, "uint64", defaultValue, parseUint64)
}
