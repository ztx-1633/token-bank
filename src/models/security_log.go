package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// SecurityLog 安全日志模型
type SecurityLog struct {
	ID        primitive.ObjectID `bson:"_id" json:"id"`
	IP        string             `bson:"ip" json:"ip"`
	UserAgent string             `bson:"userAgent" json:"userAgent"`
	Path      string             `bson:"path" json:"path"`
	Method    string             `bson:"method" json:"method"`
	Action    string             `bson:"action" json:"action"` // allowed, blocked, captcha_required
	Reason    string             `bson:"reason" json:"reason"` // rate_limit, invalid_api_key, signature_mismatch, abnormal_behavior
	Response  int                `bson:"response" json:"response"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	Metadata  map[string]interface{} `bson:"metadata" json:"metadata,omitempty"`
}

// CollectionName 返回安全日志模型的集合名称
func (SecurityLog) CollectionName() string {
	return "security_logs"
}
