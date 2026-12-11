package envx

import "strconv"

func parseUint16(s string) (uint16, error) {
	v, err := strconv.ParseUint(s, 10, 16)
	return uint16(v), err
}

// GetUint16 returns the uint16 value of the environment variable, or an error if not set or invalid.
func GetUint16(key string) (uint16, error) {
	return getParsed(key, "uint16", parseUint16)
}

// GetUint16Or returns the uint16 value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as a uint16, it returns an error.
func GetUint16Or(key string, defaultValue uint16) (uint16, error) {
	return getParsedOr(key, "uint16", defaultValue, parseUint16)
}

// MustGetUint16 returns the uint16 value of the environment variable, panicking if not set or invalid.
func MustGetUint16(key string) uint16 {
	return mustGetParsed(key, "uint16", parseUint16)
}

// MustGetUint16Or returns the uint16 value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as a uint16.
func MustGetUint16Or(key string, defaultValue uint16) uint16 {
	return mustGetParsedOr(key, "uint16", defaultValue, parseUint16)
}
