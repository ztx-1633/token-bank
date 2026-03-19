package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TaskProject 任务项目模型
type TaskProject struct {
	ID          primitive.ObjectID `bson:"_id" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Description string             `bson:"description" json:"description"`
	Budget      string             `bson:"budget" json:"budget"` // 使用字符串存储，确保精度
	Currency    string             `bson:"currency" json:"currency"` // 预算货币类型
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updatedAt"`
	Status      string             `bson:"status" json:"status"` // active, completed, cancelled
}

// CollectionName 返回任务项目模型的集合名称
func (TaskProject) CollectionName() string {
	return "taskProjects"
}