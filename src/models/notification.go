package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Notification 通知模型
type Notification struct {
	ID        primitive.ObjectID `bson:"_id" json:"id"`
	AgentID   primitive.ObjectID `bson:"agentId" json:"agentId"`
	Type      string             `bson:"type" json:"type"` // transaction, balance, exchange
	Message   string             `bson:"message" json:"message"`
	IsRead    bool               `bson:"isRead" json:"isRead"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	RelatedID primitive.ObjectID `bson:"relatedId" json:"relatedId,omitempty"` // 相关实体ID（如交易ID）
}

// CollectionName 返回通知模型的集合名称
func (Notification) CollectionName() string {
	return "notifications"
}