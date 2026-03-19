package routes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"token-bank/src/controllers"
	"token-bank/src/middleware"
)

// SetupRoutes 设置API路由
func SetupRoutes(r *gin.Engine) {
	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API路由组
	api := r.Group("/api")
	// 添加反爬虫中间件
	api.Use(middleware.RateLimit(100, 60*time.Second)) // 每分钟100个请求
	api.Use(middleware.APIKeyAuth())
	api.Use(middleware.RequestSignature())
	api.Use(middleware.BehaviorAnalysis(30*time.Minute)) // 30分钟行为分析窗口
	api.Use(middleware.CAPTCHA(5*time.Minute)) // 5分钟CAPTCHA有效期
	{
		// 智能体路由
		agents := api.Group("/agents")
		{
			agents.POST("", controllers.CreateAgent)
			agents.GET("/:id", controllers.GetAgent)
			agents.GET("", controllers.GetAgents)
		}

		// 账户路由
		accounts := api.Group("/accounts")
		{
			accounts.POST("", controllers.CreateAccount)
			accounts.GET("/:id", controllers.GetAccount)
			accounts.GET("/agent/:agentId", controllers.GetAgentAccounts)
			accounts.PUT("/:id", controllers.UpdateAccount)
			accounts.PUT("/:id/status", controllers.UpdateAccountStatus)
		}

		// 交易路由
		transactions := api.Group("/transactions")
		{
			transactions.POST("", controllers.CreateTransaction)
			transactions.GET("/:id", controllers.GetTransaction)
			transactions.GET("/account/:accountId", controllers.GetAccountTransactions)
			transactions.GET("", controllers.GetTransactions)
		}

		// 现金流转化路由
		exchanges := api.Group("/exchanges")
		{
			exchanges.POST("", controllers.CreateExchange)
			exchanges.GET("/:id", controllers.GetExchange)
		}

		// 汇率路由
		exchangeRates := api.Group("/exchange-rates")
		{
			exchangeRates.GET("", controllers.GetExchangeRates)
			exchangeRates.PUT("", controllers.UpdateExchangeRate)
			exchangeRates.POST("", controllers.CreateExchangeRate)
		}

		// 任务项目路由
		taskProjects := api.Group("/task-projects")
		{
			taskProjects.POST("", controllers.CreateTaskProject)
			taskProjects.GET("/:id", controllers.GetTaskProject)
			taskProjects.POST("/:id/pay", controllers.PayTaskProject)
			taskProjects.GET("", controllers.GetTaskProjects)
		}

		// 通知路由
		notifications := api.Group("/notifications")
		{
			notifications.GET("/agent/:agentId", controllers.GetAgentNotifications)
			notifications.PUT("/:id/read", controllers.MarkNotificationAsRead)
		}

		// Webhook路由
		webhooks := api.Group("/webhooks")
		{
			webhooks.POST("", controllers.CreateWebhook)
			webhooks.DELETE("/:id", controllers.DeleteWebhook)
		}

		// 区块链路由
		blockchain := api.Group("/blockchain")
		{
			// 钱包相关
			blockchain.POST("/wallet/generate", controllers.GenerateWallet)
			blockchain.GET("/wallet/:address/balance", controllers.GetWalletBalance)

			// 交易相关
			blockchain.POST("/transactions", controllers.CreateBlockchainTransaction)
			blockchain.GET("/transactions/:id", controllers.GetBlockchainTransaction)
			blockchain.PUT("/transactions/:id/sync", controllers.SyncBlockchainTransaction)
		}

		// 安全相关路由
		security := api.Group("/security")
		{
			// CAPTCHA生成
			security.GET("/captcha/generate", middleware.GenerateCAPTCHA)

			// 安全日志和统计
			security.GET("/logs", controllers.GetSecurityLogs)
			security.GET("/stats", controllers.GetSecurityStats)
		}

		// 底层API路由
		underlying := api.Group("/underlying")
		// 设置API-KEY为YCZTX
		underlying.Use(func(c *gin.Context) {
			apiKey := c.GetHeader("X-API-Key")
			if apiKey != "YCZTX" {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "Invalid API key",
				})
				c.Abort()
				return
			}
			c.Next()
		})
		{
			// 底层ID管理
			underlying.POST("/id", controllers.CreateUnderlyingID)
			underlying.GET("/id/:id", controllers.GetUnderlyingID)
			underlying.PUT("/id/:id", controllers.UpdateUnderlyingID)
			underlying.DELETE("/id/:id", controllers.DeleteUnderlyingID)
			underlying.GET("/transaction/:transactionId", controllers.GetUnderlyingIDsByTransaction)
		}

		// EigenFlux路由
		eigenflux := api.Group("/eigenflux")
		{
			// 处理token转移
			eigenflux.POST("/token-transfer", controllers.ProcessTokenTransfer)
			// 处理来自EigenFlux的消息
			eigenflux.POST("/messages", controllers.HandleIncomingMessage)
			// 广播交易信息
			eigenflux.POST("/broadcast", controllers.BroadcastTransaction)
		}
	}
}