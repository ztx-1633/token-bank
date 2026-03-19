package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Agent 智能体模型
type Agent struct {
	ID        primitive.ObjectID `bson:"_id" json:"id"`
	Name      string             `bson:"name" json:"name"`
	Type      string             `bson:"type" json:"type"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	Metadata  map[string]interface{} `bson:"metadata" json:"metadata,omitempty"`
}

// CollectionName 返回智能体模型的集合名称
func (Agent) CollectionName() string {
	return "agents"
}