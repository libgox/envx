package envx

import "strconv"

func parseInt32(s string) (int32, error) {
	v, err := strconv.ParseInt(s, 10, 32)
	return int32(v), err
}

// GetInt32 returns the int32 value of the environment variable, or an error if not set or invalid.
func GetInt32(key string) (int32, error) {
	return getParsed(key, "int32", parseInt32)
}

// GetInt32Or returns the int32 value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as an int32, it returns an error.
func GetInt32Or(key string, defaultValue int32) (int32, error) {
	return getParsedOr(key, "int32", defaultValue, parseInt32)
}

// MustGetInt32 returns the int32 value of the environment variable, panicking if not set or invalid.
func MustGetInt32(key string) int32 {
	return mustGetParsed(key, "int32", parseInt32)
}

// MustGetInt32Or returns the int32 value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as an int32.
func MustGetInt32Or(key string, defaultValue int32) int32 {
	return mustGetParsedOr(key, "int32", defaultValue, parseInt32)
}
