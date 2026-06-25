package middleware

import (
	"drone-forum/utils"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// 限流器结构体
type limiter struct {
	mu       sync.Mutex
	tokens   int
	lastTime time.Time
	rate     int // 每分钟允许的请求数
	burst    int // 突发容量
}

var (
	limiters = make(map[string]*limiter)
	mu       sync.RWMutex
)

// 获取或创建限流器
func getLimiter(key string, rate int) *limiter {
	mu.RLock()
	l, exists := limiters[key]
	mu.RUnlock()

	if exists {
		return l
	}

	mu.Lock()
	defer mu.Unlock()

	// 双重检查
	if l, exists = limiters[key]; exists {
		return l
	}

	l = &limiter{
		tokens:   rate,
		lastTime: time.Now(),
		rate:     rate,
		burst:    rate * 2,
	}
	limiters[key] = l
	return l
}

// allow 检查是否允许请求
func (l *limiter) allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(l.lastTime)
	l.lastTime = now

	// 补充令牌
	l.tokens += int(elapsed.Minutes() * float64(l.rate))
	if l.tokens > l.burst {
		l.tokens = l.burst
	}

	if l.tokens > 0 {
		l.tokens--
		return true
	}
	return false
}

// RateLimiter 通用限流中间件
func RateLimiter(rate int) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()
		l := getLimiter(key, rate)

		if !l.allow() {
			c.JSON(http.StatusTooManyRequests, utils.Response{
				Code: 429,
				Msg:  "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// PostLimiter 发帖限流 - 每分钟1次
func PostLimiter() gin.HandlerFunc {
	return RateLimiter(1)
}

// CommentLimiter 评论限流 - 每分钟10次
func CommentLimiter() gin.HandlerFunc {
	return RateLimiter(10)
}

// MessageLimiter 私信限流 - 每分钟5次
func MessageLimiter() gin.HandlerFunc {
	return RateLimiter(5)
}
