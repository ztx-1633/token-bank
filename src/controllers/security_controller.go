package controllers

import (
	"net/http"
	"strconv"
	"time"
	"token-bank/src/config"
	"token-bank/src/services"

	"github.com/gin-gonic/gin"
)

// SecurityController 安全控制器
type SecurityController struct {
	securityService *services.SecurityService
}

// NewSecurityController 创建安全控制器实例
func NewSecurityController(securityService *services.SecurityService) *SecurityController {
	return &SecurityController{
		securityService: securityService,
	}
}

// GetSecurityLogs 获取安全日志
func (c *SecurityController) GetSecurityLogs(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "100")
	offsetStr := ctx.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 100
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	logs, err := c.securityService.GetSecurityLogs(limit, offset)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get security logs",
		})
		return
	}

	ctx.JSON(http.StatusOK, logs)
}

// GetSecurityStats 获取安全统计信息
func (c *SecurityController) GetSecurityStats(ctx *gin.Context) {
	stats, err := c.securityService.GetSecurityStats(24 * 3600 * time.Second) // 24小时
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get security stats",
		})
		return
	}

	ctx.JSON(http.StatusOK, stats)
}

// 安全相关控制器函数（临时占位符）
func GetSecurityLogs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"logs": []gin.H{
			{
				"ip":        "192.168.1.1",
				"path":      "/api/transactions",
				"action":    "blocked",
				"reason":    "rate_limit",
				"createdAt": time.Now(),
			},
		},
	})
}

func GetSecurityStats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"totalRequests":   1000,
		"blockedRequests": 50,
		"captchaRequests": 20,
		"topBlockedIPs":   []string{"192.168.1.1", "192.168.1.2"},
		"topReasons":      map[string]int{"rate_limit": 30, "abnormal_behavior": 15, "invalid_api_key": 5},
	})
}
