package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"shortvideo/pkg/errcode"
)

type TokenBucket struct {
	capacity  int64
	tokens    int64
	rate      float64
	lastTime  time.Time
	mu        sync.Mutex
}

func NewTokenBucket(capacity int64, rate float64) *TokenBucket {
	return &TokenBucket{
		capacity: capacity,
		tokens:   capacity,
		rate:     rate,
		lastTime: time.Now(),
	}
}

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(tb.lastTime).Seconds()
	tb.tokens += int64(elapsed * tb.rate)
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}
	tb.lastTime = now
	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

var (
	globalBucket = NewTokenBucket(1000, 1000)
	ipBuckets    = make(map[string]*TokenBucket)
	ipMu         sync.RWMutex
)

func getIPBucket(ip string) *TokenBucket {
	ipMu.RLock()
	if tb, ok := ipBuckets[ip]; ok {
		ipMu.RUnlock()
		return tb
	}
	ipMu.RUnlock()
	ipMu.Lock()
	defer ipMu.Unlock()
	tb := NewTokenBucket(100, 100)
	ipBuckets[ip] = tb
	return tb
}

func GlobalRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !globalBucket.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{"code": errcode.TooManyRequests, "msg": "global rate limit"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func IPRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		tb := getIPBucket(ip)
		if !tb.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{"code": errcode.TooManyRequests, "msg": "ip rate limit"})
			c.Abort()
			return
		}
		c.Next()
	}
}
