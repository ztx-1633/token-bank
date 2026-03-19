package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// BlockchainTransaction 区块链交易模型
type BlockchainTransaction struct {
	ID              primitive.ObjectID `bson:"_id" json:"id"`
	TransactionID   string             `bson:"transactionId" json:"transactionId"` // 区块链交易哈希
	FromAddress     string             `bson:"fromAddress" json:"fromAddress"`
	ToAddress       string             `bson:"toAddress" json:"toAddress"`
	Amount          string             `bson:"amount" json:"amount"`
	TokenType       string             `bson:"tokenType" json:"tokenType"`
	Status          string             `bson:"status" json:"status"` // pending, confirmed, failed
	BlockNumber     int64              `bson:"blockNumber" json:"blockNumber"`
	GasUsed         string             `bson:"gasUsed" json:"gasUsed"`
	GasPrice        string             `bson:"gasPrice" json:"gasPrice"`
	CreatedAt       time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time          `bson:"updatedAt" json:"updatedAt"`
	Metadata        map[string]interface{} `bson:"metadata" json:"metadata,omitempty"`
}

// CollectionName 返回区块链交易模型的集合名称
func (BlockchainTransaction) CollectionName() string {
	return "blockchain_transactions"
}
