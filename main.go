package main

import (
	"context"
	"fmt"
	"log"
	"token-bank/src/config"
	"token-bank/src/routes"
	"token-bank/src/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// 初始化数据库连接
	if err := config.InitDB(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 初始化数据库索引
	if err := config.InitIndexes(); err != nil {
		log.Fatalf("Failed to create indexes: %v", err)
	}

	// 初始化区块链连接
	if err := config.InitBlockchain(); err != nil {
		log.Fatalf("Failed to connect to blockchain: %v", err)
	}

	// 初始化生态运维账户
	if err := initEcoOperationAccounts(); err != nil {
		log.Fatalf("Failed to initialize eco operation accounts: %v", err)
	}

	// 设置Gin模式
	gin.SetMode(gin.ReleaseMode)

	// 创建Gin引擎
	r := gin.Default()

	// 注册路由
	routes.SetupRoutes(r)

	// 启动服务器
	port := config.GetPort()
	fmt.Printf("Server is running on port %s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// initEcoOperationAccounts 初始化生态运维账户
func initEcoOperationAccounts() error {
	ecoService := services.NewEcoOperationService()
	ctx := context.Background()

	if err := ecoService.InitEcoOperationAccounts(ctx); err != nil {
		return fmt.Errorf("failed to initialize eco operation accounts: %w", err)
	}

	log.Println("Eco operation accounts initialized successfully")
	return nil
}