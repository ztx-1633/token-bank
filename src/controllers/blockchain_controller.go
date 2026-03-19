package controllers

import (
	"net/http"
	"token-bank/src/models"
	"token-bank/src/services"

	"github.com/gin-gonic/gin"
)

// BlockchainController 区块链控制器
type BlockchainController struct {
	blockchainService         *services.BlockchainService
	walletService             *services.WalletService
	blockchainTransactionService *services.BlockchainTransactionService
}

// NewBlockchainController 创建区块链控制器实例
func NewBlockchainController(
	blockchainService *services.BlockchainService,
	walletService *services.WalletService,
	blockchainTransactionService *services.BlockchainTransactionService,
) *BlockchainController {
	return &BlockchainController{
		blockchainService:         blockchainService,
		walletService:             walletService,
		blockchainTransactionService: blockchainTransactionService,
	}
}

// GenerateWallet 生成新钱包
func (c *BlockchainController) GenerateWallet(ctx *gin.Context) {
	privateKey, address, err := c.walletService.GenerateWallet()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate wallet",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"privateKey": privateKey,
		"address":    address,
	})
}

// GetWalletBalance 获取钱包余额
func (c *BlockchainController) GetWalletBalance(ctx *gin.Context) {
	address := ctx.Param("address")
	if !c.walletService.ValidateAddress(address) {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid address format",
		})
		return
	}

	balance, err := c.walletService.GetBalance(address)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get balance",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"address": address,
		"balance": balance.String(),
	})
}

// CreateBlockchainTransaction 创建区块链交易
func (c *BlockchainController) CreateBlockchainTransaction(ctx *gin.Context) {
	var req struct {
		FromAddress string `json:"fromAddress" binding:"required"`
		ToAddress   string `json:"toAddress" binding:"required"`
		Amount      string `json:"amount" binding:"required"`
		TokenType   string `json:"tokenType" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	transaction, err := c.blockchainTransactionService.CreateTransaction(
		req.FromAddress,
		req.ToAddress,
		req.Amount,
		req.TokenType,
	)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create transaction",
		})
		return
	}

	ctx.JSON(http.StatusCreated, transaction)
}

// GetBlockchainTransaction 获取区块链交易
func (c *BlockchainController) GetBlockchainTransaction(ctx *gin.Context) {
	id := ctx.Param("id")
	transaction, err := c.blockchainTransactionService.GetTransaction(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Transaction not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, transaction)
}

// SyncBlockchainTransaction 同步区块链交易状态
func (c *BlockchainController) SyncBlockchainTransaction(ctx *gin.Context) {
	id := ctx.Param("id")
	err := c.blockchainTransactionService.SyncTransactionStatus(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to sync transaction status",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Transaction status synced",
	})
}
