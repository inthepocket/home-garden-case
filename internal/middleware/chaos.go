// Package middleware provides HTTP middleware that deliberately injects
// failures and latency.
package middleware

import (
	"net/http"
	"strings"
)

// ChaosConfig controls the deliberate failure injection.
type ChaosConfig struct {
	ErrorRate  float64 // percentage 0-100; 0 disables
	MinDelayMS int
	MaxDelayMS int // 0 disables the delay
}

// Chaos combines the random error and slow response middleware.
func Chaos(config ChaosConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		handler := RandomError(config.ErrorRate)(next)
		return SlowResponse(config.MinDelayMS, config.MaxDelayMS)(handler)
	}
}

func skipChaos(path string) bool {
	return strings.HasPrefix(path, "/docs") ||
		strings.HasPrefix(path, "/openapi") ||
		strings.HasPrefix(path, "/schemas")
}
