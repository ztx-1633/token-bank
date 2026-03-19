package controllers

import (
	"net/http"
	"token-bank\src\models"
	"token-bank\src\services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UnderlyingController 底层ID控制器
type UnderlyingController struct {
	underlyingService *services.UnderlyingService
}

// NewUnderlyingController 创建底层ID控制器实例
func NewUnderlyingController(underlyingService *services.UnderlyingService) *UnderlyingController {
	return &UnderlyingController{
		underlyingService: underlyingService,
	}
}

// CreateUnderlyingID 创建底层ID
func (c *UnderlyingController) CreateUnderlyingID(ctx *gin.Context) {
	var req struct {
		TransactionID string `json:"transactionId" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	underlyingID, err := c.underlyingService.CreateUnderlyingID(ctx, req.TransactionID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create underlying ID",
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"underlyingId": underlyingID,
	})
}

// GetUnderlyingID 获取底层ID信息
func (c *UnderlyingController) GetUnderlyingID(ctx *gin.Context) {
	id := ctx.Param("id")

	underlyingInfo, err := c.underlyingService.GetUnderlyingID(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Underlying ID not found",
		})
		return
	}

	ctx.JSON(http.StatusOK, underlyingInfo)
}

// UpdateUnderlyingID 更新底层ID信息
func (c *UnderlyingController) UpdateUnderlyingID(ctx *gin.Context) {
	id := ctx.Param("id")
	var req struct {
		Metadata map[string]interface{} `json:"metadata"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	err := c.underlyingService.UpdateUnderlyingID(ctx, id, req.Metadata)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update underlying ID",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Underlying ID updated successfully",
	})
}

// DeleteUnderlyingID 删除底层ID
func (c *UnderlyingController) DeleteUnderlyingID(ctx *gin.Context) {
	id := ctx.Param("id")

	err := c.underlyingService.DeleteUnderlyingID(ctx, id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete underlying ID",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Underlying ID deleted successfully",
	})
}

// GetUnderlyingIDsByTransaction 获取交易的底层ID列表
func (c *UnderlyingController) GetUnderlyingIDsByTransaction(ctx *gin.Context) {
	transactionID := ctx.Param("transactionId")

	underlyingIDs, err := c.underlyingService.GetUnderlyingIDsByTransaction(ctx, transactionID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get underlying IDs",
		})
		return
	}

	ctx.JSON(http.StatusOK, underlyingIDs)
}

// 底层API控制器函数（临时占位符）
func CreateUnderlyingID(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"underlyingId": "ZTX-123456",
	})
}

func GetUnderlyingID(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"id":           c.Param("id"),
		"transactionId": "tx-123456",
		"createdAt":     "2026-03-19T12:00:00Z",
	})
}

func UpdateUnderlyingID(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Underlying ID updated successfully",
	})
}

func DeleteUnderlyingID(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Underlying ID deleted successfully",
	})
}

func GetUnderlyingIDsByTransaction(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"underlyingIds": []string{"ZTX-123456", "ZTX-789012"},
	})
}
