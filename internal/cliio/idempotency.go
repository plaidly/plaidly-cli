package cliio

import "github.com/google/uuid"

func NewIdempotencyKey() string {
	return uuid.New().String()
}

func ResolveIdempotencyKey(supplied string) string {
	if supplied != "" {
		return supplied
	}
	return NewIdempotencyKey()
}
