package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIKeyAuth API密钥认证中间件
func APIKeyAuth() gin.HandlerFunc {
	// 实际应用中，API密钥应该从配置或数据库中获取
	validAPIKeys := map[string]bool{
		"test-api-key": true,
		"prod-api-key": true,
	}

	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "API key is required",
			})
			c.Abort()
			return
		}

		if !validAPIKeys[apiKey] {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
