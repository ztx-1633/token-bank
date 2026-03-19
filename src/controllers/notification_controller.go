package controllers

import (
	"context"
	"net/http"
	"token-bank/src/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GetAgentNotifications 获取智能体的通知
func GetAgentNotifications(c *gin.Context) {
	agentID := c.Param("agentId")
	objectID, err := primitive.ObjectIDFromHex(agentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid agent ID"})
		return
	}

	// 使用通知服务获取智能体的通知
	notificationService := services.NewNotificationService()
	notifications, err := notificationService.GetAgentNotifications(context.Background(), objectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, notifications)
}

// MarkNotificationAsRead 标记通知为已读
func MarkNotificationAsRead(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	// 使用通知服务标记通知为已读
	notificationService := services.NewNotificationService()
	err = notificationService.MarkNotificationAsRead(context.Background(), objectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read successfully"})
}

// CreateWebhook 注册Webhook回调
func CreateWebhook(c *gin.Context) {
	var webhook struct {
		AgentID   primitive.ObjectID `json:"agentId"`
		URL       string             `json:"url"`
		EventType string             `json:"eventType"` // transaction, balance, exchange
	}

	if err := c.ShouldBindJSON(&webhook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用通知服务创建Webhook
	notificationService := services.NewNotificationService()
	result, err := notificationService.CreateWebhook(
		context.Background(),
		webhook.AgentID,
		webhook.URL,
		webhook.EventType,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// DeleteWebhook 删除Webhook回调
func DeleteWebhook(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook ID"})
		return
	}

	// 使用通知服务删除Webhook
	notificationService := services.NewNotificationService()
	err = notificationService.DeleteWebhook(context.Background(), objectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Webhook deleted successfully"})
}