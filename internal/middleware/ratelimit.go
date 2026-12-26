package middleware

import (
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/response"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type rateLimiter struct {
	mu        sync.Mutex
	clients   map[string]*client
	every     time.Duration
	burst     int
	lastSweep time.Time
}

func newRateLimiter(every time.Duration, burst int) *rateLimiter {
	return &rateLimiter{clients: map[string]*client{}, every: every, burst: burst}
}

func (rl *rateLimiter) allow(key string, now time.Time) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	refill := rl.every * time.Duration(rl.burst)
	if now.Sub(rl.lastSweep) > refill {
		for k, c := range rl.clients {
			if now.Sub(c.lastSeen) > refill {
				delete(rl.clients, k)
			}
		}
		rl.lastSweep = now
	}

	c, ok := rl.clients[key]
	if !ok {
		c = &client{limiter: rate.NewLimiter(rate.Every(rl.every), rl.burst)}
		rl.clients[key] = c
	}
	c.lastSeen = now
	return c.limiter.AllowN(now, 1)
}

func RateLimit(every time.Duration, burst int) gin.HandlerFunc {
	l := newRateLimiter(every, burst)
	retryAfter := strconv.Itoa(int(math.Ceil(every.Seconds())))
	return func(c *gin.Context) {
		if !l.allow(c.ClientIP(), time.Now()) {
			c.Header("Retry-After", retryAfter)
			response.Error(c, apperror.ErrTooManyRequests)
			c.Abort()
			return
		}
		c.Next()
	}
}
