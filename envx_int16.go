package envx

import "strconv"

func parseInt16(s string) (int16, error) {
	v, err := strconv.ParseInt(s, 10, 16)
	return int16(v), err
}

// GetInt16 returns the int16 value of the environment variable, or an error if not set or invalid.
func GetInt16(key string) (int16, error) {
	return getParsed(key, "int16", parseInt16)
}

// GetInt16Or returns the int16 value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as an int16, it returns an error.
func GetInt16Or(key string, defaultValue int16) (int16, error) {
	return getParsedOr(key, "int16", defaultValue, parseInt16)
}

// MustGetInt16 returns the int16 value of the environment variable, panicking if not set or invalid.
func MustGetInt16(key string) int16 {
	return mustGetParsed(key, "int16", parseInt16)
}

// MustGetInt16Or returns the int16 value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as an int16.
func MustGetInt16Or(key string, defaultValue int16) int16 {
	return mustGetParsedOr(key, "int16", defaultValue, parseInt16)
}
