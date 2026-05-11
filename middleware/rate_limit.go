package middleware

import (
	"blog_system/logger"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type RateLimiter struct {
	requests map[string][]time.Time
	mu       sync.RWMutex
	limit    int
	window   time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
	}

	go rl.cleanup()

	return rl
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for ip, times := range rl.requests {
			var valid []time.Time
			for _, t := range times {
				if now.Sub(t) < rl.window {
					valid = append(valid, t)
				}
			}
			if len(valid) == 0 {
				delete(rl.requests, ip)
			} else {
				rl.requests[ip] = valid
			}
		}
		rl.mu.Unlock()
	}
}

func (rl *RateLimiter) isAllowed(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-rl.window)

	var valid []time.Time
	for _, t := range rl.requests[ip] {
		if t.After(windowStart) {
			valid = append(valid, t)
		}
	}

	if len(valid) >= rl.limit {
		rl.requests[ip] = valid
		return false
	}

	rl.requests[ip] = append(valid, now)
	return true
}

type RateLimitConfig struct {
	Limit      int
	WindowSecs int
}

func RateLimitMiddleware(config RateLimitConfig) gin.HandlerFunc {
	limiter := NewRateLimiter(config.Limit, time.Duration(config.WindowSecs)*time.Second)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		if !limiter.isAllowed(ip) {
			requestID, _ := c.Get(ContextRequestID)
			logger.Warn("[%s] Rate limit exceeded for IP: %s", requestID, ip)

			c.JSON(http.StatusTooManyRequests, ErrorResponse{
				Success:   false,
				Error:     "Rate limit exceeded. Please try again later.",
				RequestID: requestID.(string),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
