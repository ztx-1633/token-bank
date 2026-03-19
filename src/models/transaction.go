package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Transaction 交易模型
type Transaction struct {
	ID            primitive.ObjectID `bson:"_id" json:"id"`
	FromAccountID primitive.ObjectID `bson:"fromAccountId" json:"fromAccountId"`
	ToAccountID   primitive.ObjectID `bson:"toAccountId" json:"toAccountId"`
	Amount        string             `bson:"amount" json:"amount"` // 使用字符串存储，确保精度
	TokenType     string             `bson:"tokenType" json:"tokenType"` // USD, CNY, EUR等
	Status        string             `bson:"status" json:"status"` // pending, completed, failed
	CreatedAt     time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt     time.Time          `bson:"updatedAt" json:"updatedAt"`
	TransactionID string             `bson:"transactionId" json:"transactionId"` // 交易唯一标识
	UnderlyingID  string             `bson:"underlyingId" json:"underlyingId"` // 底层ID，格式：ZTX-xxx
	Metadata      map[string]interface{} `bson:"metadata" json:"metadata,omitempty"`
}

// CollectionName 返回交易模型的集合名称
func (Transaction) CollectionName() string {
	return "transactions"
}