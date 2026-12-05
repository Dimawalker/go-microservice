package utils

import (
    "net/http"

    "golang.org/x/time/rate"
)

var Limiter = rate.NewLimiter(rate.Limit(1000), 1000)

func RateLimitMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if !Limiter.Allow() {
            http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
            return
        }
        next.ServeHTTP(w, r)
    })
}