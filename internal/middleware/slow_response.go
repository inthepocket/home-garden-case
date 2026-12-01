package middleware

import (
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
)

// SlowResponse returns a middleware that delays every response by a random time in [minMS, maxMS].
func SlowResponse(minMS, maxMS int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if maxMS <= 0 {
			return next
		}
		if minMS > maxMS {
			minMS = maxMS
		}
		if minMS < 0 {
			minMS = 0
		}
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if skipChaos(request.URL.Path) {
				next.ServeHTTP(writer, request)
				return
			}
			delay := time.Duration(minMS+rand.IntN(maxMS-minMS+1)) * time.Millisecond
			next.ServeHTTP(&delayWriter{ResponseWriter: writer, ctx: request, delay: delay}, request)
		})
	}
}

// delayWriter waits before the first byte of the response is written.
type delayWriter struct {
	http.ResponseWriter
	ctx   *http.Request
	delay time.Duration
	once  sync.Once
}

func (delayed *delayWriter) wait() {
	delayed.once.Do(func() {
		timer := time.NewTimer(delayed.delay)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-delayed.ctx.Context().Done():
		}
	})
}

func (delayed *delayWriter) WriteHeader(code int) {
	delayed.wait()
	delayed.ResponseWriter.WriteHeader(code)
}

func (delayed *delayWriter) Write(data []byte) (int, error) {
	delayed.wait()
	return delayed.ResponseWriter.Write(data)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (delayed *delayWriter) Unwrap() http.ResponseWriter { return delayed.ResponseWriter }
