package controllers

import (
	"context"
	"net/http"
	"time"
	"token-bank/src/config"
	"token-bank/src/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CreateAgent 创建智能体
func CreateAgent(c *gin.Context) {
	var agent models.Agent
	if err := c.ShouldBindJSON(&agent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 生成ObjectID和创建时间
	agent.ID = primitive.NewObjectID()
	agent.CreatedAt = time.Now()

	// 保存到数据库
	db := config.GetDB().Database("token-bank")
	_, err := db.Collection((models.Agent{}).CollectionName()).InsertOne(context.Background(), agent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create agent"})
		return
	}

	c.JSON(http.StatusCreated, agent)
}

// GetAgent 获取智能体信息
func GetAgent(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid agent ID"})
		return
	}

	db := config.GetDB().Database("token-bank")
	var agent models.Agent
	err = db.Collection((models.Agent{}).CollectionName()).FindOne(context.Background(), gin.H{"_id": objectID}).Decode(&agent)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Agent not found"})
		return
	}

	c.JSON(http.StatusOK, agent)
}

// GetAgents 获取智能体列表
func GetAgents(c *gin.Context) {
	db := config.GetDB().Database("token-bank")
	cursor, err := db.Collection((models.Agent{}).CollectionName()).Find(context.Background(), gin.H{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get agents"})
		return
	}
	defer cursor.Close(context.Background())

	var agents []models.Agent
	if err := cursor.All(context.Background(), &agents); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode agents"})
		return
	}

	c.JSON(http.StatusOK, agents)
}

// 区块链相关控制器函数（临时占位符）
func GenerateWallet(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"privateKey": "0x1234567890abcdef",
		"address":    "0x0000000000000000000000000000000000000000",
	})
}

func GetWalletBalance(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"address": c.Param("address"),
		"balance": "1000",
	})
}

func CreateBlockchainTransaction(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"id":          "1",
		"fromAddress": "0x0000000000000000000000000000000000000000",
		"toAddress":   "0x1111111111111111111111111111111111111111",
		"amount":      "100",
		"status":      "pending",
	})
}

func GetBlockchainTransaction(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"id":          c.Param("id"),
		"fromAddress": "0x0000000000000000000000000000000000000000",
		"toAddress":   "0x1111111111111111111111111111111111111111",
		"amount":      "100",
		"status":      "completed",
	})
}

func SyncBlockchainTransaction(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Transaction status synced",
	})
}