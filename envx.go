package envx

import (
	"fmt"
	"os"
)

func getParsed[T any](key, typeName string, parse func(string) (T, error)) (T, error) {
	var zero T
	raw := os.Getenv(key)
	if raw == "" {
		return zero, NewNotSetError(key)
	}
	val, err := parse(raw)
	if err != nil {
		return zero, fmt.Errorf("invalid %s value for %s: %s: %w", typeName, key, raw, err)
	}
	return val, nil
}

func getParsedOr[T any](key, typeName string, defaultValue T, parse func(string) (T, error)) (T, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return defaultValue, nil
	}
	val, err := parse(raw)
	if err != nil {
		return defaultValue, fmt.Errorf("invalid %s value for %s: %s: %w", typeName, key, raw, err)
	}
	return val, nil
}

func mustGetParsed[T any](key, typeName string, parse func(string) (T, error)) T {
	val, err := getParsed(key, typeName, parse)
	if err != nil {
		panic(err)
	}
	return val
}

func mustGetParsedOr[T any](key, typeName string, defaultValue T, parse func(string) (T, error)) T {
	val, err := getParsedOr(key, typeName, defaultValue, parse)
	if err != nil {
		panic(err)
	}
	return val
}
