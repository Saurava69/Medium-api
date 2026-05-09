package middleware

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/saurav/medium-api/internal/model"
	"golang.org/x/time/rate"
)

type ipLimiter struct {
	limiter *rate.Limiter
}

var (
	limiters = make(map[string]*ipLimiter)
	mu       sync.Mutex
)

func getLimiter(ip string, r rate.Limit, burst int) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	if l, exists := limiters[ip]; exists {
		return l.limiter
	}

	l := rate.NewLimiter(r, burst)
	limiters[ip] = &ipLimiter{limiter: l}
	return l
}

func RateLimit(requestsPerMinute int) gin.HandlerFunc {
	r := rate.Limit(float64(requestsPerMinute) / 60.0)
	burst := requestsPerMinute

	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := getLimiter(ip, r, burst)

		if !limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, model.ErrorResponse{
				Error: "rate limit exceeded",
				Code:  http.StatusTooManyRequests,
			})
			return
		}
		c.Next()
	}
}
