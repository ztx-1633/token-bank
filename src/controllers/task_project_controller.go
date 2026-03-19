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

// CreateTaskProject 创建任务项目
func CreateTaskProject(c *gin.Context) {
	var taskProject models.TaskProject
	if err := c.ShouldBindJSON(&taskProject); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 生成ObjectID和时间戳
	taskProject.ID = primitive.NewObjectID()
	taskProject.CreatedAt = time.Now()
	taskProject.UpdatedAt = time.Now()

	// 保存到数据库
	db := config.GetDB().Database("token-bank")
	_, err := db.Collection((models.TaskProject{}).CollectionName()).InsertOne(context.Background(), taskProject)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task project"})
		return
	}

	c.JSON(http.StatusCreated, taskProject)
}

// GetTaskProject 获取任务项目信息
func GetTaskProject(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task project ID"})
		return
	}

	db := config.GetDB().Database("token-bank")
	var taskProject models.TaskProject
	err = db.Collection((models.TaskProject{}).CollectionName()).FindOne(context.Background(), gin.H{"_id": objectID}).Decode(&taskProject)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task project not found"})
		return
	}

	c.JSON(http.StatusOK, taskProject)
}

// PayTaskProject 为任务项目支付token
func PayTaskProject(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task project ID"})
		return
	}

	var payment struct {
		AccountID primitive.ObjectID `json:"accountId"`
		Amount    string             `json:"amount"`
		TokenType string             `json:"tokenType"`
	}

	if err := c.ShouldBindJSON(&payment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 保存支付记录（简化处理，实际应该包含账户余额更新和交易记录）
	db := config.GetDB().Database("token-bank")

	// 生成支付交易ID
	paymentID := primitive.NewObjectID()

	// 保存支付记录（这里可以根据实际需求设计支付记录模型）
	_, err = db.Collection("payments").InsertOne(
		context.Background(),
		gin.H{
			"_id":         paymentID,
			"taskProjectId": objectID,
			"accountId":   payment.AccountID,
			"amount":      payment.Amount,
			"tokenType":   payment.TokenType,
			"createdAt":   time.Now(),
			"status":      "completed",
		},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to pay task project"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":          paymentID,
		"taskProjectId": objectID,
		"accountId":    payment.AccountID,
		"amount":       payment.Amount,
		"tokenType":    payment.TokenType,
		"status":       "completed",
		"createdAt":    time.Now(),
	})
}

// GetTaskProjects 获取任务项目列表
func GetTaskProjects(c *gin.Context) {
	db := config.GetDB().Database("token-bank")

	// 构建查询条件
	filter := gin.H{}

	// 支持按状态筛选
	if status := c.Query("status"); status != "" {
		filter["status"] = status
	}

	cursor, err := db.Collection((models.TaskProject{}).CollectionName()).Find(context.Background(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task projects"})
		return
	}
	defer cursor.Close(context.Background())

	var taskProjects []models.TaskProject
	if err := cursor.All(context.Background(), &taskProjects); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode task projects"})
		return
	}

	c.JSON(http.StatusOK, taskProjects)
}