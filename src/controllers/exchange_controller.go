package controllers

import (
	"context"
	"net/http"
	"token-bank/src/models"
	"token-bank/src/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CreateExchange 创建兑换交易
func CreateExchange(c *gin.Context) {
	var exchange struct {
		FromAccountID primitive.ObjectID `json:"fromAccountId"`
		ToAccountID   primitive.ObjectID `json:"toAccountId"`
		Amount        string             `json:"amount"`
		FromCurrency  string             `json:"fromCurrency"`
		ToCurrency    string             `json:"toCurrency"`
	}

	if err := c.ShouldBindJSON(&exchange); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用汇率服务创建兑换交易
	exchangeService := services.NewExchangeService()
	result, err := exchangeService.CreateExchange(
		context.Background(),
		exchange.FromAccountID,
		exchange.ToAccountID,
		exchange.Amount,
		exchange.FromCurrency,
		exchange.ToCurrency,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// GetExchange 获取兑换信息
func GetExchange(c *gin.Context) {
	id := c.Param("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid exchange ID"})
		return
	}

	// 使用汇率服务获取兑换信息
	exchangeService := services.NewExchangeService()
	exchange, err := exchangeService.GetExchange(context.Background(), objectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Exchange not found"})
		return
	}

	c.JSON(http.StatusOK, exchange)
}

// CreateExchangeRate 创建新汇率
func CreateExchangeRate(c *gin.Context) {
	var exchangeRate models.ExchangeRate
	if err := c.ShouldBindJSON(&exchangeRate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用汇率服务创建汇率
	exchangeService := services.NewExchangeService()
	result, err := exchangeService.CreateExchangeRate(context.Background(), exchangeRate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// UpdateExchangeRate 更新汇率信息
func UpdateExchangeRate(c *gin.Context) {
	var update struct {
		BaseCurrency   string `json:"baseCurrency"`
		TargetCurrency string `json:"targetCurrency"`
		Rate           string `json:"rate"`
	}

	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用汇率服务更新汇率
	exchangeService := services.NewExchangeService()
	err := exchangeService.UpdateExchangeRate(
		context.Background(),
		update.BaseCurrency,
		update.TargetCurrency,
		update.Rate,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Exchange rate updated successfully"})
}

// GetExchangeRates 获取汇率信息
func GetExchangeRates(c *gin.Context) {
	// 构建查询条件
	filter := make(map[string]interface{})

	// 支持按基准货币筛选
	if baseCurrency := c.Query("baseCurrency"); baseCurrency != "" {
		filter["baseCurrency"] = baseCurrency
	}

	// 支持按目标货币筛选
	if targetCurrency := c.Query("targetCurrency"); targetCurrency != "" {
		filter["targetCurrency"] = targetCurrency
	}

	// 使用汇率服务获取汇率列表
	exchangeService := services.NewExchangeService()
	exchangeRates, err := exchangeService.GetExchangeRates(context.Background(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, exchangeRates)
}