package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// UserBehavior 用户行为记录
type UserBehavior struct {
	IP        string    `json:"ip"`
	UserAgent string    `json:"userAgent"`
	Path      string    `json:"path"`
	Method    string    `json:"method"`
	Timestamp time.Time `json:"timestamp"`
	Response  int       `json:"response"`
}

// BehaviorAnalyzer 行为分析器
type BehaviorAnalyzer struct {
	behaviors map[string][]UserBehavior
	mutex     sync.RWMutex
	timeWindow time.Duration
}

// NewBehaviorAnalyzer 创建行为分析器
func NewBehaviorAnalyzer(timeWindow time.Duration) *BehaviorAnalyzer {
	analyzer := &BehaviorAnalyzer{
		behaviors:  make(map[string][]UserBehavior),
		timeWindow: timeWindow,
	}

	// 启动清理过期行为记录的goroutine
	go analyzer.cleanup()

	return analyzer
}

// cleanup 清理过期的行为记录
func (a *BehaviorAnalyzer) cleanup() {
	for {
		time.Sleep(a.timeWindow)
		a.mutex.Lock()
		for ip, behaviors := range a.behaviors {
			var validBehaviors []UserBehavior
			now := time.Now()
			for _, behavior := range behaviors {
				if now.Sub(behavior.Timestamp) < a.timeWindow {
					validBehaviors = append(validBehaviors, behavior)
				}
			}
			if len(validBehaviors) == 0 {
				delete(a.behaviors, ip)
			} else {
				a.behaviors[ip] = validBehaviors
			}
		}
		a.mutex.Unlock()
	}
}

// RecordBehavior 记录用户行为
func (a *BehaviorAnalyzer) RecordBehavior(c *gin.Context, responseCode int) {
	ip := c.ClientIP()
	behavior := UserBehavior{
		IP:        ip,
		UserAgent: c.Request.UserAgent(),
		Path:      c.Request.URL.Path,
		Method:    c.Request.Method,
		Timestamp: time.Now(),
		Response:  responseCode,
	}

	a.mutex.Lock()
	a.behaviors[ip] = append(a.behaviors[ip], behavior)
	a.mutex.Unlock()
}

// DetectAnomaly 检测异常行为
func (a *BehaviorAnalyzer) DetectAnomaly(ip string) bool {
	a.mutex.RLock()
	behaviors := a.behaviors[ip]
	a.mutex.RUnlock()

	if len(behaviors) < 5 {
		return false
	}

	// 检查请求频率
	now := time.Now()
	recentRequests := 0
	for _, behavior := range behaviors {
		if now.Sub(behavior.Timestamp) < 10*time.Second {
			recentRequests++
		}
	}
	if recentRequests > 20 {
		return true
	}

	// 检查错误率
	errorCount := 0
	for _, behavior := range behaviors {
		if behavior.Response >= 400 {
			errorCount++
		}
	}
	if float64(errorCount)/float64(len(behaviors)) > 0.5 {
		return true
	}

	// 检查路径访问模式
	pathCount := make(map[string]int)
	for _, behavior := range behaviors {
		pathCount[behavior.Path]++
	}
	if len(pathCount) == 1 && len(behaviors) > 10 {
		return true
	}

	return false
}

// BehaviorAnalysis 行为分析中间件
func BehaviorAnalysis(timeWindow time.Duration) gin.HandlerFunc {
	analyzer := NewBehaviorAnalyzer(timeWindow)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		// 检测异常行为
		if analyzer.DetectAnomaly(ip) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Abnormal behavior detected",
			})
			c.Abort()
			return
		}

		// 处理请求
		c.Next()

		// 记录行为
		responseCode := c.Writer.Status()
		analyzer.RecordBehavior(c, responseCode)
	}
}
