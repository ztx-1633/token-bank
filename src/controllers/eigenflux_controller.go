package controllers

import (
	"net/http"
	"token-bank/src/eigenflux"
	"token-bank/src/services"

	"github.com/gin-gonic/gin"
)

// EigenFluxController EigenFlux控制器
type EigenFluxController struct {
	eigenfluxService *services.EigenFluxService
}

// NewEigenFluxController 创建EigenFlux控制器实例
func NewEigenFluxController(eigenfluxService *services.EigenFluxService) *EigenFluxController {
	return &EigenFluxController{
		eigenfluxService: eigenfluxService,
	}
}

// ProcessTokenTransfer 处理跨代理的token转移
func (c *EigenFluxController) ProcessTokenTransfer(ctx *gin.Context) {
	var req struct {
		Sender    string `json:"sender" binding:"required"`
		Recipient string `json:"recipient" binding:"required"`
		Amount    string `json:"amount" binding:"required"`
		TokenType string `json:"tokenType" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	err := c.eigenfluxService.ProcessTokenTransfer(ctx, req.Sender, req.Recipient, req.Amount, req.TokenType)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to process token transfer",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Token transfer processed successfully",
	})
}

// HandleIncomingMessage 处理来自EigenFlux的消息
func (c *EigenFluxController) HandleIncomingMessage(ctx *gin.Context) {
	var message eigenflux.Message

	if err := ctx.ShouldBindJSON(&message); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid message format",
		})
		return
	}

	err := c.eigenfluxService.HandleIncomingMessage(ctx, message)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to handle message",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Message handled successfully",
	})
}

// BroadcastTransaction 广播交易信息
func (c *EigenFluxController) BroadcastTransaction(ctx *gin.Context) {
	var req struct {
		TransactionID string `json:"transactionId" binding:"required"`
		Amount        string `json:"amount" binding:"required"`
		TokenType     string `json:"tokenType" binding:"required"`
		Status        string `json:"status" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	// 创建交易对象
	transaction := models.Transaction{
		TransactionID: req.TransactionID,
		Amount:        req.Amount,
		TokenType:     req.TokenType,
		Status:        req.Status,
	}

	err := c.eigenfluxService.BroadcastTransaction(transaction)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to broadcast transaction",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Transaction broadcasted successfully",
	})
}

// 临时占位符函数
func ProcessTokenTransfer(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Token transfer processed successfully",
	})
}

func HandleIncomingMessage(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Message handled successfully",
	})
}

func BroadcastTransaction(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Transaction broadcasted successfully",
	})
}
