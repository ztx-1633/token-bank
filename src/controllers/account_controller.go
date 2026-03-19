package controllers

import (
	"context"
	"net/http"
	"time"
	"token-bank/src/config"
	"token-bank/src/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CreateAccount 创建账户
func CreateAccount(c *gin.Context) {
	var account models.Account
	if err := c.ShouldBindJSON(&account); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 生成ObjectID和时间戳
	account.ID = primitive.NewObjectID()
	account.CreatedAt = time.Now()
	account.UpdatedAt = time.Now()

	// 保存到数据库
	db := config.GetDB().Database("token-bank")
	_, err := db.Collection((models.Account{}).CollectionName()).InsertOne(context.Background(), account)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create account"})
		return
	}

	c.JSON(http.StatusCreated, account)
}

// GetAccount 获取账户信息
func GetAccount(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}

	db := config.GetDB().Database("token-bank")
	var account models.Account
	err = db.Collection((models.Account{}).CollectionName()).FindOne(context.Background(), gin.H{"_id": objectID}).Decode(&account)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
		return
	}

	c.JSON(http.StatusOK, account)
}

// GetAgentAccounts 获取智能体的所有账户
func GetAgentAccounts(c *gin.Context) {
	agentID := c.Param("agentId")
	objectID, err := primitive.ObjectIDFromHex(agentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid agent ID"})
		return
	}

	db := config.GetDB().Database("token-bank")
	cursor, err := db.Collection((models.Account{}).CollectionName()).Find(context.Background(), gin.H{"agentId": objectID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get accounts"})
		return
	}
	defer cursor.Close(context.Background())

	var accounts []models.Account
	if err := cursor.All(context.Background(), &accounts); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode accounts"})
		return
	}

	c.JSON(http.StatusOK, accounts)
}

// UpdateAccount 更新账户信息
func UpdateAccount(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新时间戳
	updates["updatedAt"] = time.Now()

	db := config.GetDB().Database("token-bank")
	_, err = db.Collection((models.Account{}).CollectionName()).UpdateOne(context.Background(), gin.H{"_id": objectID}, gin.H{"$set": updates})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update account"})
		return
	}

	// 获取更新后的账户信息
	var account models.Account
	err = db.Collection((models.Account{}).CollectionName()).FindOne(context.Background(), gin.H{"_id": objectID}).Decode(&account)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
		return
	}

	c.JSON(http.StatusOK, account)
}

// UpdateAccountStatus 更新账户状态
func UpdateAccountStatus(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}

	var statusUpdate struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&statusUpdate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db := config.GetDB().Database("token-bank")
	_, err = db.Collection((models.Account{}).CollectionName()).UpdateOne(
		context.Background(),
		gin.H{"_id": objectID},
		gin.H{"$set": gin.H{"status": statusUpdate.Status, "updatedAt": time.Now()}},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update account status"})
		return
	}

	// 获取更新后的账户信息
	var account models.Account
	err = db.Collection((models.Account{}).CollectionName()).FindOne(context.Background(), gin.H{"_id": objectID}).Decode(&account)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
		return
	}

	c.JSON(http.StatusOK, account)
}