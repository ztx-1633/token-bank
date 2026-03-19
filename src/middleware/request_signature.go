package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// RequestSignature 请求签名验证中间件
func RequestSignature() gin.HandlerFunc {
	// 实际应用中，密钥应该从配置或环境变量中获取
	secretKey := "your-secret-key"

	return func(c *gin.Context) {
		// 获取签名和时间戳
		signature := c.GetHeader("X-Signature")
		timestamp := c.GetHeader("X-Timestamp")

		if signature == "" || timestamp == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Signature and timestamp are required",
			})
			c.Abort()
			return
		}

		// 检查时间戳是否过期（5分钟内有效）
		ts, err := time.Parse(time.RFC3339, timestamp)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid timestamp format",
			})
			c.Abort()
			return
		}

		if time.Since(ts) > 5*time.Minute {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Timestamp expired",
			})
			c.Abort()
			return
		}

		// 读取请求体
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to read request body",
			})
			c.Abort()
			return
		}

		// 重置请求体，以便后续处理
		c.Request.Body = io.NopCloser(strings.NewReader(string(body)))

		// 构建签名内容
		content := timestamp + string(body)

		// 计算签名
		h := hmac.New(sha256.New, []byte(secretKey))
		h.Write([]byte(content))
		expectedSignature := hex.EncodeToString(h.Sum(nil))

		// 验证签名
		if signature != expectedSignature {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid signature",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
