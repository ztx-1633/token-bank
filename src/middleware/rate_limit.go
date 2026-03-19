package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// IPRateLimiter IP速率限制器
type IPRateLimiter struct {
	ips    map[string][]time.Time
	mutex  sync.RWMutex
	limit  int           // 时间窗口内的最大请求数
	window time.Duration // 时间窗口
}

// NewIPRateLimiter 创建新的IP速率限制器
func NewIPRateLimiter(limit int, window time.Duration) *IPRateLimiter {
	limiter := &IPRateLimiter{
		ips:    make(map[string][]time.Time),
		limit:  limit,
		window: window,
	}

	// 启动清理过期记录的goroutine
	go limiter.cleanup()

	return limiter
}

// cleanup 清理过期的IP记录
func (l *IPRateLimiter) cleanup() {
	for {
		time.Sleep(l.window)
		l.mutex.Lock()
		for ip, times := range l.ips {
			var validTimes []time.Time
			now := time.Now()
			for _, t := range times {
				if now.Sub(t) < l.window {
					validTimes = append(validTimes, t)
				}
			}
			if len(validTimes) == 0 {
				delete(l.ips, ip)
			} else {
				l.ips[ip] = validTimes
			}
		}
		l.mutex.Unlock()
	}
}

// Allow 检查IP是否允许请求
func (l *IPRateLimiter) Allow(ip string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	times := l.ips[ip]
	now := time.Now()

	// 清理过期的时间记录
	var validTimes []time.Time
	for _, t := range times {
		if now.Sub(t) < l.window {
			validTimes = append(validTimes, t)
		}
	}

	// 检查是否超过限制
	if len(validTimes) >= l.limit {
		l.ips[ip] = validTimes
		return false
	}

	// 添加新的时间记录
	l.ips[ip] = append(validTimes, now)
	return true
}

// RateLimit 速率限制中间件
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	limiter := NewIPRateLimiter(limit, window)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !limiter.Allow(ip) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
