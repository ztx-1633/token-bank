package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ExchangeRate 汇率模型
type ExchangeRate struct {
	ID            primitive.ObjectID `bson:"_id" json:"id"`
	BaseCurrency  string             `bson:"baseCurrency" json:"baseCurrency"` // 基准货币
	TargetCurrency string            `bson:"targetCurrency" json:"targetCurrency"` // 目标货币
	Rate          string             `bson:"rate" json:"rate"` // 兑换汇率，使用字符串存储，确保精度
	EffectiveDate time.Time          `bson:"effectiveDate" json:"effectiveDate"` // 生效日期
	ExpiryDate    time.Time          `bson:"expiryDate" json:"expiryDate"` // 过期日期
	UpdatedAt     time.Time          `bson:"updatedAt" json:"updatedAt"` // 更新时间
}

// CollectionName 返回汇率模型的集合名称
func (ExchangeRate) CollectionName() string {
	return "exchangeRates"
}