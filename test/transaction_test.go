package test

import (
	"context"
	"testing"
	"token-bank\src\models"
	"token-bank\src\services"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestCreateTransaction 测试交易创建和费用提取
func TestCreateTransaction(t *testing.T) {
	// 创建交易服务实例
	transactionService := services.NewTransactionService()
	ctx := context.Background()

	// 创建测试交易
	transaction := models.Transaction{
		FromAccountID: primitive.NewObjectID(),
		ToAccountID:   primitive.NewObjectID(),
		Amount:        "1000",
		TokenType:     "USD",
		Status:        "pending",
	}

	// 创建交易
	result, err := transactionService.CreateTransaction(ctx, transaction)
	if err != nil {
		t.Errorf("Failed to create transaction: %v", err)
		return
	}

	// 验证交易创建成功
	if result == nil {
		t.Error("Transaction result is nil")
		return
	}

	// 验证底层ID生成
	if result.UnderlyingID == "" {
		t.Error("Underlying ID is empty")
	}

	// 验证交易状态
	if result.Status != "completed" {
		t.Errorf("Expected status 'completed', got '%s'", result.Status)
	}

	// 验证费用信息
	if result.Metadata == nil {
		t.Error("Metadata is nil")
		return
	}

	fee, ok := result.Metadata["ecoOperationFee"].(string)
	if !ok {
		t.Error("Eco operation fee not found in metadata")
		return
	}

	if fee == "" {
		t.Error("Eco operation fee is empty")
	}

	t.Logf("Transaction created successfully: %s", result.ID.Hex())
	t.Logf("Underlying ID: %s", result.UnderlyingID)
	t.Logf("Eco operation fee: %s", fee)
}

// TestUnderlyingIDGeneration 测试底层ID生成
func TestUnderlyingIDGeneration(t *testing.T) {
	// 创建底层ID服务实例
	underlyingService := services.NewUnderlyingService()
	ctx := context.Background()

	// 生成底层ID
	underlyingID, err := underlyingService.CreateUnderlyingID(ctx, "test-transaction-id")
	if err != nil {
		t.Errorf("Failed to create underlying ID: %v", err)
		return
	}

	// 验证底层ID格式
	if underlyingID == "" {
		t.Error("Underlying ID is empty")
		return
	}

	// 验证底层ID前缀
	if len(underlyingID) < 4 || underlyingID[:3] != "ZTX" {
		t.Errorf("Underlying ID should start with 'ZTX', got '%s'", underlyingID)
		return
	}

	t.Logf("Underlying ID generated successfully: %s", underlyingID)
}
