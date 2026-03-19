package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Account 账户模型
type Account struct {
	ID          primitive.ObjectID `bson:"_id" json:"id"`
	AgentID     primitive.ObjectID `bson:"agentId" json:"agentId"`
	Balance     string             `bson:"balance" json:"balance"` // 使用字符串存储，确保精度
	TokenType   string             `bson:"tokenType" json:"tokenType"` // USD, CNY, EUR等
	AccountType string             `bson:"accountType" json:"accountType"` // normal, eco_operation
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updatedAt"`
	Status      string             `bson:"status" json:"status"` // active, frozen, closed
}

// CollectionName 返回账户模型的集合名称
func (Account) CollectionName() string {
	return "accounts"
}