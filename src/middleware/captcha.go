package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// CAPTCHAStore CAPTCHA存储
type CAPTCHAStore struct {
	store  map[string]CAPTCHAData
	mutex  sync.RWMutex
	timeout time.Duration
}

// CAPTCHAData CAPTCHA数据
type CAPTCHAData struct {
	Answer     string    `json:"answer"`
	CreatedAt  time.Time `json:"createdAt"`
}

// NewCAPTCHAStore 创建CAPTCHA存储
func NewCAPTCHAStore(timeout time.Duration) *CAPTCHAStore {
	store := &CAPTCHAStore{
		store:   make(map[string]CAPTCHAData),
		timeout: timeout,
	}

	// 启动清理过期CAPTCHA的goroutine
	go store.cleanup()

	return store
}

// cleanup 清理过期的CAPTCHA
func (s *CAPTCHAStore) cleanup() {
	for {
		time.Sleep(s.timeout)
		s.mutex.Lock()
		for id, data := range s.store {
			if time.Since(data.CreatedAt) > s.timeout {
				delete(s.store, id)
			}
		}
		s.mutex.Unlock()
	}
}

// Set 设置CAPTCHA
func (s *CAPTCHAStore) Set(id, answer string) {
	s.mutex.Lock()
	s.store[id] = CAPTCHAData{
		Answer:     answer,
		CreatedAt:  time.Now(),
	}
	s.mutex.Unlock()
}

// Verify 验证CAPTCHA
func (s *CAPTCHAStore) Verify(id, answer string) bool {
	s.mutex.RLock()
	data, exists := s.store[id]
	s.mutex.RUnlock()

	if !exists {
		return false
	}

	if time.Since(data.CreatedAt) > s.timeout {
		// 清理过期的CAPTCHA
		s.mutex.Lock()
		delete(s.store, id)
		s.mutex.Unlock()
		return false
	}

	return data.Answer == answer
}

// CAPTCHA CAPTCHA验证中间件
func CAPTCHA(timeout time.Duration) gin.HandlerFunc {
	store := NewCAPTCHAStore(timeout)

	return func(c *gin.Context) {
		// 检查是否需要CAPTCHA验证
		// 这里可以根据行为分析结果决定是否需要验证
		// 暂时只对特定路径进行验证
		if c.Request.URL.Path == "/api/transactions" && c.Request.Method == "POST" {
			captchaID := c.GetHeader("X-CAPTCHA-ID")
			captchaAnswer := c.GetHeader("X-CAPTCHA-Answer")

			if captchaID == "" || captchaAnswer == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "CAPTCHA is required",
					"captchaRequired": true,
				})
				c.Abort()
				return
			}

			if !store.Verify(captchaID, captchaAnswer) {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "Invalid CAPTCHA",
					"captchaRequired": true,
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// GenerateCAPTCHA 生成CAPTCHA
func GenerateCAPTCHA(c *gin.Context) {
	// 这里实现CAPTCHA生成逻辑
	// 暂时返回模拟数据
	c.JSON(http.StatusOK, gin.H{
		"id":     "captcha_123",
		"image":  "base64_encoded_image",
		"answer": "1234", // 实际应用中不应该返回答案
	})
}
