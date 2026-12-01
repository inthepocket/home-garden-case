package middleware

import (
	"math/rand/v2"
	"net/http"
)

// RandomError returns a middleware that answers with a 500 for a percentage of requests.
func RandomError(rate float64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if rate <= 0 {
			return next
		}
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if !skipChaos(request.URL.Path) && rand.Float64()*100 < rate {
				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(http.StatusInternalServerError)
				_, _ = writer.Write([]byte(`{"error":"Internal server error","details":["Random error thrown"]}` + "\n"))
				return
			}
			next.ServeHTTP(writer, request)
		})
	}
}
