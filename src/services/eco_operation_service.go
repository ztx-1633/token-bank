package services

import (
	"context"
	"fmt"
	"time"
	"token-bank/src/config"
	"token-bank/src/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// EcoOperationService 生态运维服务
type EcoOperationService struct {
	db *mongo.Database
}

// NewEcoOperationService 创建生态运维服务实例
func NewEcoOperationService() *EcoOperationService {
	return &EcoOperationService{
		db: config.GetDB().Database("token-bank"),
	}
}

// InitEcoOperationAccounts 初始化生态运维账户
func (s *EcoOperationService) InitEcoOperationAccounts(ctx context.Context) error {
	// 支持的币种
	tokenTypes := []string{"USD", "CNY", "EUR"}

	for _, tokenType := range tokenTypes {
		// 检查是否已存在该币种的生态运维账户
		var existingAccount models.Account
		err := s.db.Collection((models.Account{}).CollectionName()).FindOne(
			ctx,
			primitive.M{
				"accountType": "eco_operation",
				"tokenType":   tokenType,
			},
		).Decode(&existingAccount)

		if err == nil {
			// 账户已存在，跳过
			continue
		}

		if err != mongo.ErrNoDocuments {
			// 其他错误
			return fmt.Errorf("failed to check existing eco operation account: %w", err)
		}

		// 创建新的生态运维账户
		ecoAccount := models.Account{
			ID:          primitive.NewObjectID(),
			AgentID:     primitive.NewObjectID(), // 系统代理ID
			Balance:     "0",
			TokenType:   tokenType,
			AccountType: "eco_operation",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Status:      "active",
		}

		_, err = s.db.Collection((models.Account{}).CollectionName()).InsertOne(ctx, ecoAccount)
		if err != nil {
			return fmt.Errorf("failed to create eco operation account: %w", err)
		}

		fmt.Printf("Created eco operation account for %s\n", tokenType)
	}

	return nil
}

// GetEcoOperationAccount 获取生态运维账户
func (s *EcoOperationService) GetEcoOperationAccount(ctx context.Context, tokenType string) (*models.Account, error) {
	var account models.Account
	err := s.db.Collection((models.Account{}).CollectionName()).FindOne(
		ctx,
		primitive.M{
			"accountType": "eco_operation",
			"tokenType":   tokenType,
		},
	).Decode(&account)

	if err != nil {
		return nil, fmt.Errorf("failed to get eco operation account: %w", err)
	}

	return &account, nil
}

// UpdateEcoOperationAccountBalance 更新生态运维账户余额
func (s *EcoOperationService) UpdateEcoOperationAccountBalance(ctx context.Context, tokenType string, amount string) error {
	// 获取生态运维账户
	account, err := s.GetEcoOperationAccount(ctx, tokenType)
	if err != nil {
		return err
	}

	// 更新余额
	_, err = s.db.Collection((models.Account{}).CollectionName()).UpdateOne(
		ctx,
		primitive.M{"_id": account.ID},
		primitive.M{
			"$set": primitive.M{
				"balance":   amount,
				"updatedAt": time.Now(),
			},
		},
	)

	if err != nil {
		return fmt.Errorf("failed to update eco operation account balance: %w", err)
	}

	return nil
}
