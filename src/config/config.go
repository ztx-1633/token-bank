package config

import (
	"context"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	DB *mongo.Client
)

// InitDB 初始化数据库连接
func InitDB() error {
	// 获取MongoDB连接字符串
	mongoURI := getEnv("MONGO_URI", "mongodb://localhost:27017")

	// 设置连接选项
	options := options.Client().ApplyURI(mongoURI)

	// 连接到MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options)
	if err != nil {
		return err
	}

	// 测试连接
	if err := client.Ping(ctx, nil); err != nil {
		return err
	}

	DB = client
	return nil
}

// GetDB 获取数据库实例
func GetDB() *mongo.Client {
	return DB
}

// GetPort 获取服务器端口
func GetPort() string {
	return getEnv("PORT", "8080")
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}