package controllers

import (
	"context"
	"net/http"
	"token-bank/src/models"
	"token-bank/src/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CreateTransaction 创建交易
func CreateTransaction(c *gin.Context) {
	var transaction models.Transaction
	if err := c.ShouldBindJSON(&transaction); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用交易服务创建交易
	transactionService := services.NewTransactionService()
	result, err := transactionService.CreateTransaction(context.Background(), transaction)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// GetTransaction 获取交易信息
func GetTransaction(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction ID"})
		return
	}

	// 使用交易服务获取交易信息
	transactionService := services.NewTransactionService()
	transaction, err := transactionService.GetTransaction(context.Background(), objectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

// GetAccountTransactions 获取账户的交易记录
func GetAccountTransactions(c *gin.Context) {
	accountID := c.Param("accountId")
	objectID, err := primitive.ObjectIDFromHex(accountID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}

	// 使用交易服务获取账户的交易记录
	transactionService := services.NewTransactionService()
	transactions, err := transactionService.GetAccountTransactions(context.Background(), objectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get transactions"})
		return
	}

	c.JSON(http.StatusOK, transactions)
}

// GetTransactions 获取交易列表（支持筛选）
func GetTransactions(c *gin.Context) {
	// 构建查询条件
	filter := make(map[string]interface{})

	// 支持按状态筛选
	if status := c.Query("status"); status != "" {
		filter["status"] = status
	}

	// 支持按token类型筛选
	if tokenType := c.Query("tokenType"); tokenType != "" {
		filter["tokenType"] = tokenType
	}

	// 使用交易服务获取交易列表
	transactionService := services.NewTransactionService()
	transactions, err := transactionService.GetTransactions(context.Background(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get transactions"})
		return
	}

	c.JSON(http.StatusOK, transactions)
}