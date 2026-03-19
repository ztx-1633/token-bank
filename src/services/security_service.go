package services

import (
	"context"
	"fmt"
	"time"
	"token-bank/src/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// SecurityService 安全服务
type SecurityService struct {
	db *mongo.Database
}

// NewSecurityService 创建安全服务实例
func NewSecurityService(db *mongo.Database) *SecurityService {
	return &SecurityService{
		db: db,
	}
}

// LogSecurityEvent 记录安全事件
func (s *SecurityService) LogSecurityEvent(ip, userAgent, path, method, action, reason string, response int, metadata map[string]interface{}) error {
	log := &models.SecurityLog{
		ID:        primitive.NewObjectID(),
		IP:        ip,
		UserAgent: userAgent,
		Path:      path,
		Method:    method,
		Action:    action,
		Reason:    reason,
		Response:  response,
		CreatedAt: time.Now(),
		Metadata:  metadata,
	}

	collection := s.db.Collection(log.CollectionName())
	_, err := collection.InsertOne(context.Background(), log)
	if err != nil {
		return fmt.Errorf("failed to log security event: %w", err)
	}

	return nil
}

// GetSecurityLogs 获取安全日志
func (s *SecurityService) GetSecurityLogs(limit, offset int) ([]models.SecurityLog, error) {
	collection := s.db.Collection((&models.SecurityLog{}).CollectionName())

	cursor, err := collection.Find(
		context.Background(),
		map[string]interface{}{},
		&mongo.FindOptions{
			Limit:  int64(limit),
			Skip:   int64(offset),
			Sort:   map[string]interface{}{"createdAt": -1},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get security logs: %w", err)
	}
	defer cursor.Close(context.Background())

	var logs []models.SecurityLog
	if err := cursor.All(context.Background(), &logs); err != nil {
		return nil, fmt.Errorf("failed to decode security logs: %w", err)
	}

	return logs, nil
}

// GetSecurityStats 获取安全统计信息
func (s *SecurityService) GetSecurityStats(timeRange time.Duration) (map[string]interface{}, error) {
	// 这里实现安全统计逻辑
	// 暂时返回模拟数据
	return map[string]interface{}{
		"totalRequests":   1000,
		"blockedRequests": 50,
		"captchaRequests": 20,
		"topBlockedIPs":   []string{"192.168.1.1", "192.168.1.2"},
		"topReasons":      map[string]int{"rate_limit": 30, "abnormal_behavior": 15, "invalid_api_key": 5},
	}, nil
}
