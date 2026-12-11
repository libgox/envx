package envx

import "time"

// GetDuration returns the duration value of the environment variable, or an error if not set or invalid.
func GetDuration(key string) (time.Duration, error) {
	return getParsed(key, "duration", time.ParseDuration)
}

// GetDurationOr returns the duration value of the environment variable, or defaultValue if not set.
// If the variable is set but cannot be parsed as a duration, it returns an error.
func GetDurationOr(key string, defaultValue time.Duration) (time.Duration, error) {
	return getParsedOr(key, "duration", defaultValue, time.ParseDuration)
}

// MustGetDuration returns the duration value of the environment variable, panicking if not set or invalid.
func MustGetDuration(key string) time.Duration {
	return mustGetParsed(key, "duration", time.ParseDuration)
}

// MustGetDurationOr returns the duration value of the environment variable, or defaultValue if not set.
// It panics if the variable is set but cannot be parsed as a duration.
func MustGetDurationOr(key string, defaultValue time.Duration) time.Duration {
	return mustGetParsedOr(key, "duration", defaultValue, time.ParseDuration)
}
