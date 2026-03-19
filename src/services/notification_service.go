package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"token-bank/src/config"
	"token-bank/src/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// NotificationService 通知服务
type NotificationService struct {
	db *mongo.Database
}

// NewNotificationService 创建通知服务实例
func NewNotificationService() *NotificationService {
	return &NotificationService{
		db: config.GetDB().Database("token-bank"),
	}
}

// CreateNotification 创建通知
func (s *NotificationService) CreateNotification(ctx context.Context, notification models.Notification) (*models.Notification, error) {
	// 生成ObjectID和时间戳
	notification.ID = primitive.NewObjectID()
	notification.CreatedAt = time.Now()
	notification.IsRead = false

	// 保存到数据库
	_, err := s.db.Collection((models.Notification{}).CollectionName()).InsertOne(ctx, notification)
	if err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	// 异步触发Webhook回调
	go s.triggerWebhook(notification)

	return &notification, nil
}

// GetAgentNotifications 获取智能体的通知
func (s *NotificationService) GetAgentNotifications(ctx context.Context, agentID primitive.ObjectID) ([]models.Notification, error) {
	cursor, err := s.db.Collection((models.Notification{}).CollectionName()).Find(
		ctx,
		primitive.M{"agentId": agentID},
		// 按创建时间倒序排序，最新的通知在前
		&mongo.FindOptions{Sort: primitive.M{"createdAt": -1}},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get notifications: %w", err)
	}
	defer cursor.Close(ctx)

	var notifications []models.Notification
	if err := cursor.All(ctx, &notifications); err != nil {
		return nil, fmt.Errorf("failed to decode notifications: %w", err)
	}

	return notifications, nil
}

// MarkNotificationAsRead 标记通知为已读
func (s *NotificationService) MarkNotificationAsRead(ctx context.Context, id primitive.ObjectID) error {
	_, err := s.db.Collection((models.Notification{}).CollectionName()).UpdateOne(
		ctx,
		primitive.M{"_id": id},
		primitive.M{"$set": primitive.M{"isRead": true}},
	)
	if err != nil {
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}

	return nil
}

// CreateWebhook 创建Webhook
func (s *NotificationService) CreateWebhook(ctx context.Context, agentID primitive.ObjectID, url, eventType string) (map[string]interface{}, error) {
	// 生成Webhook ID
	webhookID := primitive.NewObjectID()

	// 保存Webhook配置
	webhook := map[string]interface{}{
		"_id":       webhookID,
		"agentId":   agentID,
		"url":       url,
		"eventType": eventType,
		"createdAt": time.Now(),
	}

	_, err := s.db.Collection("webhooks").InsertOne(ctx, webhook)
	if err != nil {
		return nil, fmt.Errorf("failed to create webhook: %w", err)
	}

	return webhook, nil
}

// DeleteWebhook 删除Webhook
func (s *NotificationService) DeleteWebhook(ctx context.Context, id primitive.ObjectID) error {
	_, err := s.db.Collection("webhooks").DeleteOne(ctx, primitive.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete webhook: %w", err)
	}

	return nil
}

// GetWebhooksByAgentAndEventType 根据智能体ID和事件类型获取Webhook列表
func (s *NotificationService) GetWebhooksByAgentAndEventType(ctx context.Context, agentID primitive.ObjectID, eventType string) ([]map[string]interface{}, error) {
	cursor, err := s.db.Collection("webhooks").Find(
		ctx,
		primitive.M{
			"agentId":   agentID,
			"eventType": eventType,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get webhooks: %w", err)
	}
	defer cursor.Close(ctx)

	var webhooks []map[string]interface{}
	if err := cursor.All(ctx, &webhooks); err != nil {
		return nil, fmt.Errorf("failed to decode webhooks: %w", err)
	}

	return webhooks, nil
}

// triggerWebhook 触发Webhook回调
func (s *NotificationService) triggerWebhook(notification models.Notification) {
	ctx := context.Background()

	// 获取智能体的Webhook列表
	webhooks, err := s.GetWebhooksByAgentAndEventType(ctx, notification.AgentID, notification.Type)
	if err != nil {
		fmt.Printf("Failed to get webhooks: %v\n", err)
		return
	}

	// 准备回调数据
	payload, err := json.Marshal(notification)
	if err != nil {
		fmt.Printf("Failed to marshal notification: %v\n", err)
		return
	}

	// 发送Webhook回调
	for _, webhook := range webhooks {
		url, ok := webhook["url"].(string)
		if !ok {
			continue
		}

		// 创建HTTP请求
		req, err := http.NewRequest("POST", url, nil)
		if err != nil {
			fmt.Printf("Failed to create request: %v\n", err)
			continue
		}

		// 设置请求头
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Webhook-Event", notification.Type)

		// 发送请求
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Printf("Failed to send webhook: %v\n", err)
			continue
		}
		resp.Body.Close()

		// 检查响应状态
		if resp.StatusCode != http.StatusOK {
			fmt.Printf("Webhook response status: %d\n", resp.StatusCode)
		}
	}
}