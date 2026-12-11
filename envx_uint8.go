package envx

import "strconv"

func parseUint8(s string) (uint8, error) {
	v, err := strconv.ParseUint(s, 10, 8)
	return uint8(v), err
}

// GetUint8 returns the uint8 value of the environment variable, or an error if not set or invalid.
func GetUint8(key string) (uint8, error) {
	return getParsed(key, "uint8", parseUint8)
}

// GetUint8Or returns the uint8 value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as a uint8, it returns an error.
func GetUint8Or(key string, defaultValue uint8) (uint8, error) {
	return getParsedOr(key, "uint8", defaultValue, parseUint8)
}

// MustGetUint8 returns the uint8 value of the environment variable, panicking if not set or invalid.
func MustGetUint8(key string) uint8 {
	return mustGetParsed(key, "uint8", parseUint8)
}

// MustGetUint8Or returns the uint8 value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as a uint8.
func MustGetUint8Or(key string, defaultValue uint8) uint8 {
	return mustGetParsedOr(key, "uint8", defaultValue, parseUint8)
}
