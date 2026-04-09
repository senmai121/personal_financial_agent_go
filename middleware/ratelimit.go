package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type fixedWindow struct {
	mu     sync.Mutex
	count  int
	reset  time.Time
	limit  int
	window time.Duration
}

func (fw *fixedWindow) allow() bool {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if time.Now().After(fw.reset) {
		fw.count = 0
		fw.reset = time.Now().Add(fw.window)
	}
	if fw.count >= fw.limit {
		return false
	}
	fw.count++
	return true
}

// RateLimit creates a global fixed-window rate limiter (limit requests per minute)
func RateLimit(limit int) gin.HandlerFunc {
	fw := &fixedWindow{
		limit:  limit,
		window: time.Minute,
		reset:  time.Now().Add(time.Minute),
	}
	return func(c *gin.Context) {
		if !fw.allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
			return
		}
		c.Next()
	}
}
