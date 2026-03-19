package services

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"
	"token-bank/src/config"
	"token-bank/src/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// TransactionService 交易服务
type TransactionService struct {
	db *mongo.Database
}

// NewTransactionService 创建交易服务实例
func NewTransactionService() *TransactionService {
	return &TransactionService{
		db: config.GetDB().Database("token-bank"),
	}
}

// CreateTransaction 创建交易
func (s *TransactionService) CreateTransaction(ctx context.Context, transaction models.Transaction) (*models.Transaction, error) {
	// 生成交易ID和时间戳
	transaction.ID = primitive.NewObjectID()
	transaction.CreatedAt = time.Now()
	transaction.UpdatedAt = time.Now()

	// 生成底层ID
	transaction.UnderlyingID = fmt.Sprintf("ZTX-%s", transaction.ID.Hex())

	// 开始事务
	session, err := s.db.Client().StartSession()
	if err != nil {
		return nil, err
	}
	defer session.EndSession(ctx)

	// 执行事务
	var result *models.Transaction
	err = session.WithTransaction(ctx, func(sessionCtx context.Context) error {
		// 获取付款账户
		var fromAccount models.Account
		err := s.db.Collection((models.Account{}).CollectionName()).FindOne(sessionCtx, primitive.M{"_id": transaction.FromAccountID}).Decode(&fromAccount)
		if err != nil {
			return fmt.Errorf("failed to get from account: %w", err)
		}

		// 检查账户状态
		if fromAccount.Status != "active" {
			return errors.New("from account is not active")
		}

		// 检查余额
		fromBalance, ok := new(big.Float).SetString(fromAccount.Balance)
		if !ok {
			return errors.New("invalid from account balance")
		}

		amount, ok := new(big.Float).SetString(transaction.Amount)
		if !ok {
			return errors.New("invalid transaction amount")
		}

		// 计算生态运维费用（0.01%）
		feeRate := new(big.Float).SetString("0.0001")
		fee := new(big.Float).Mul(amount, feeRate)

		// 检查余额是否足够（包括费用）
		totalAmount := new(big.Float).Add(amount, fee)
		if fromBalance.Cmp(totalAmount) < 0 {
			return errors.New("insufficient balance including eco operation fee")
		}

		// 获取收款账户
		var toAccount models.Account
		err = s.db.Collection((models.Account{}).CollectionName()).FindOne(sessionCtx, primitive.M{"_id": transaction.ToAccountID}).Decode(&toAccount)
		if err != nil {
			return fmt.Errorf("failed to get to account: %w", err)
		}

		// 检查收款账户状态
		if toAccount.Status != "active" {
			return errors.New("to account is not active")
		}

		// 获取生态运维账户
		ecoService := NewEcoOperationService()
		ecoAccount, err := ecoService.GetEcoOperationAccount(sessionCtx, transaction.TokenType)
		if err != nil {
			return fmt.Errorf("failed to get eco operation account: %w", err)
		}

		// 更新付款账户余额（扣除本金和费用）
		newFromBalance := new(big.Float).Sub(fromBalance, totalAmount)
		_, err = s.db.Collection((models.Account{}).CollectionName()).UpdateOne(
			sessionCtx,
			primitive.M{"_id": transaction.FromAccountID},
			primitive.M{"$set": primitive.M{
				"balance":   newFromBalance.String(),
				"updatedAt": time.Now(),
			}},
		)
		if err != nil {
			return fmt.Errorf("failed to update from account balance: %w", err)
		}

		// 更新收款账户余额（只添加本金）
		toBalance, ok := new(big.Float).SetString(toAccount.Balance)
		if !ok {
			return errors.New("invalid to account balance")
		}
		newToBalance := new(big.Float).Add(toBalance, amount)
		_, err = s.db.Collection((models.Account{}).CollectionName()).UpdateOne(
			sessionCtx,
			primitive.M{"_id": transaction.ToAccountID},
			primitive.M{"$set": primitive.M{
				"balance":   newToBalance.String(),
				"updatedAt": time.Now(),
			}},
		)
		if err != nil {
			return fmt.Errorf("failed to update to account balance: %w", err)
		}

		// 更新生态运维账户余额（添加费用）
		ecoBalance, ok := new(big.Float).SetString(ecoAccount.Balance)
		if !ok {
			return errors.New("invalid eco operation account balance")
		}
		newEcoBalance := new(big.Float).Add(ecoBalance, fee)
		_, err = s.db.Collection((models.Account{}).CollectionName()).UpdateOne(
			sessionCtx,
			primitive.M{"_id": ecoAccount.ID},
			primitive.M{"$set": primitive.M{
				"balance":   newEcoBalance.String(),
				"updatedAt": time.Now(),
			}},
		)
		if err != nil {
			return fmt.Errorf("failed to update eco operation account balance: %w", err)
		}

		// 添加费用信息到交易元数据
		if transaction.Metadata == nil {
			transaction.Metadata = make(map[string]interface{})
		}
		transaction.Metadata["ecoOperationFee"] = fee.String()
		transaction.Metadata["ecoOperationAccount"] = ecoAccount.ID.Hex()

		// 保存交易记录
		transaction.Status = "completed"
		_, err = s.db.Collection((models.Transaction{}).CollectionName()).InsertOne(sessionCtx, transaction)
		if err != nil {
			return fmt.Errorf("failed to create transaction: %w", err)
		}

		// 创建通知
		notificationService := NewNotificationService()
		notification := models.Notification{
			AgentID:   fromAccount.AgentID,
			Type:      "transaction",
			Message:   fmt.Sprintf("Transaction completed: %s %s sent to account %s, eco fee: %s %s", transaction.Amount, transaction.TokenType, transaction.ToAccountID.Hex(), fee.String(), transaction.TokenType),
			RelatedID: transaction.ID,
		}
		_, err = notificationService.CreateNotification(sessionCtx, notification)
		if err != nil {
			// 通知创建失败不影响交易
			fmt.Printf("Failed to create notification: %v\n", err)
		}

		// 为收款方创建通知
		notification = models.Notification{
			AgentID:   toAccount.AgentID,
			Type:      "transaction",
			Message:   fmt.Sprintf("Transaction received: %s %s from account %s", transaction.Amount, transaction.TokenType, transaction.FromAccountID.Hex()),
			RelatedID: transaction.ID,
		}
		_, err = notificationService.CreateNotification(sessionCtx, notification)
		if err != nil {
			// 通知创建失败不影响交易
			fmt.Printf("Failed to create notification: %v\n", err)
		}

		result = &transaction
		return nil
	})

	if err != nil {
		// 如果交易失败，更新交易状态为失败
		transaction.Status = "failed"
		s.db.Collection((models.Transaction{}).CollectionName()).InsertOne(ctx, transaction)
		return nil, err
	}

	return result, nil
}

// GetTransaction 获取交易信息
func (s *TransactionService) GetTransaction(ctx context.Context, id primitive.ObjectID) (*models.Transaction, error) {
	var transaction models.Transaction
	err := s.db.Collection((models.Transaction{}).CollectionName()).FindOne(ctx, primitive.M{"_id": id}).Decode(&transaction)
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

// GetAccountTransactions 获取账户的交易记录
func (s *TransactionService) GetAccountTransactions(ctx context.Context, accountID primitive.ObjectID) ([]models.Transaction, error) {
	cursor, err := s.db.Collection((models.Transaction{}).CollectionName()).Find(
		ctx,
		primitive.M{"$or": []primitive.M{
			{"fromAccountId": accountID},
			{"toAccountId": accountID},
		}},
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var transactions []models.Transaction
	if err := cursor.All(ctx, &transactions); err != nil {
		return nil, err
	}

	return transactions, nil
}

// GetTransactions 获取交易列表（支持筛选）
func (s *TransactionService) GetTransactions(ctx context.Context, filter map[string]interface{}) ([]models.Transaction, error) {
	cursor, err := s.db.Collection((models.Transaction{}).CollectionName()).Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var transactions []models.Transaction
	if err := cursor.All(ctx, &transactions); err != nil {
		return nil, err
	}

	return transactions, nil
}