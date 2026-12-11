package envx

import "strconv"

func parseUint32(s string) (uint32, error) {
	v, err := strconv.ParseUint(s, 10, 32)
	return uint32(v), err
}

// GetUint32 returns the uint32 value of the environment variable, or an error if not set or invalid.
func GetUint32(key string) (uint32, error) {
	return getParsed(key, "uint32", parseUint32)
}

// GetUint32Or returns the uint32 value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as a uint32, it returns an error.
func GetUint32Or(key string, defaultValue uint32) (uint32, error) {
	return getParsedOr(key, "uint32", defaultValue, parseUint32)
}

// MustGetUint32 returns the uint32 value of the environment variable, panicking if not set or invalid.
func MustGetUint32(key string) uint32 {
	return mustGetParsed(key, "uint32", parseUint32)
}

// MustGetUint32Or returns the uint32 value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as a uint32.
func MustGetUint32Or(key string, defaultValue uint32) uint32 {
	return mustGetParsedOr(key, "uint32", defaultValue, parseUint32)
}
