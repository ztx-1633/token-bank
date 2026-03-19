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

// ExchangeService 汇率服务
type ExchangeService struct {
	db *mongo.Database
}

// NewExchangeService 创建汇率服务实例
func NewExchangeService() *ExchangeService {
	return &ExchangeService{
		db: config.GetDB().Database("token-bank"),
	}
}

// CreateExchangeRate 创建新汇率
func (s *ExchangeService) CreateExchangeRate(ctx context.Context, exchangeRate models.ExchangeRate) (*models.ExchangeRate, error) {
	// 生成ObjectID和时间戳
	exchangeRate.ID = primitive.NewObjectID()
	exchangeRate.UpdatedAt = time.Now()

	// 保存到数据库
	_, err := s.db.Collection((models.ExchangeRate{}).CollectionName()).InsertOne(ctx, exchangeRate)
	if err != nil {
		return nil, fmt.Errorf("failed to create exchange rate: %w", err)
	}

	return &exchangeRate, nil
}

// UpdateExchangeRate 更新汇率信息
func (s *ExchangeService) UpdateExchangeRate(ctx context.Context, baseCurrency, targetCurrency, rate string) error {
	_, err := s.db.Collection((models.ExchangeRate{}).CollectionName()).UpdateOne(
		ctx,
		primitive.M{
			"baseCurrency":   baseCurrency,
			"targetCurrency": targetCurrency,
		},
		primitive.M{
			"$set": primitive.M{
				"rate":      rate,
				"updatedAt": time.Now(),
			},
		},
	)
	if err != nil {
		return fmt.Errorf("failed to update exchange rate: %w", err)
	}

	return nil
}

// GetExchangeRate 获取汇率信息
func (s *ExchangeService) GetExchangeRate(ctx context.Context, baseCurrency, targetCurrency string) (*models.ExchangeRate, error) {
	var exchangeRate models.ExchangeRate
	err := s.db.Collection((models.ExchangeRate{}).CollectionName()).FindOne(
		ctx,
		primitive.M{
			"baseCurrency":   baseCurrency,
			"targetCurrency": targetCurrency,
		},
	).Decode(&exchangeRate)
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange rate: %w", err)
	}

	return &exchangeRate, nil
}

// GetExchangeRates 获取汇率列表
func (s *ExchangeService) GetExchangeRates(ctx context.Context, filter map[string]interface{}) ([]models.ExchangeRate, error) {
	cursor, err := s.db.Collection((models.ExchangeRate{}).CollectionName()).Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange rates: %w", err)
	}
	defer cursor.Close(ctx)

	var exchangeRates []models.ExchangeRate
	if err := cursor.All(ctx, &exchangeRates); err != nil {
		return nil, fmt.Errorf("failed to decode exchange rates: %w", err)
	}

	return exchangeRates, nil
}

// CreateExchange 创建兑换交易
func (s *ExchangeService) CreateExchange(ctx context.Context, fromAccountID, toAccountID primitive.ObjectID, amount, fromCurrency, toCurrency string) (map[string]interface{}, error) {
	// 开始事务
	session, err := s.db.Client().StartSession()
	if err != nil {
		return nil, err
	}
	defer session.EndSession(ctx)

	// 执行事务
	var result map[string]interface{}
	err = session.WithTransaction(ctx, func(sessionCtx context.Context) error {
		// 获取付款账户
		var fromAccount models.Account
		err := s.db.Collection((models.Account{}).CollectionName()).FindOne(sessionCtx, primitive.M{"_id": fromAccountID}).Decode(&fromAccount)
		if err != nil {
			return fmt.Errorf("failed to get from account: %w", err)
		}

		// 检查账户状态
		if fromAccount.Status != "active" {
			return errors.New("from account is not active")
		}

		// 检查货币类型
		if fromAccount.TokenType != fromCurrency {
			return errors.New("from account currency does not match")
		}

		// 检查余额
		fromBalance, ok := new(big.Float).SetString(fromAccount.Balance)
		if !ok {
			return errors.New("invalid from account balance")
		}

		exchangeAmount, ok := new(big.Float).SetString(amount)
		if !ok {
			return errors.New("invalid exchange amount")
		}

		if fromBalance.Cmp(exchangeAmount) < 0 {
			return errors.New("insufficient balance")
		}

		// 获取收款账户
		var toAccount models.Account
		err = s.db.Collection((models.Account{}).CollectionName()).FindOne(sessionCtx, primitive.M{"_id": toAccountID}).Decode(&toAccount)
		if err != nil {
			return fmt.Errorf("failed to get to account: %w", err)
		}

		// 检查账户状态
		if toAccount.Status != "active" {
			return errors.New("to account is not active")
		}

		// 检查货币类型
		if toAccount.TokenType != toCurrency {
			return errors.New("to account currency does not match")
		}

		// 获取汇率
		exchangeRate, err := s.GetExchangeRate(sessionCtx, fromCurrency, toCurrency)
		if err != nil {
			return fmt.Errorf("failed to get exchange rate: %w", err)
		}

		// 计算兑换金额
		rate, ok := new(big.Float).SetString(exchangeRate.Rate)
		if !ok {
			return errors.New("invalid exchange rate")
		}
		convertedAmount := new(big.Float).Mul(exchangeAmount, rate)

		// 更新付款账户余额
		newFromBalance := new(big.Float).Sub(fromBalance, exchangeAmount)
		_, err = s.db.Collection((models.Account{}).CollectionName()).UpdateOne(
			sessionCtx,
			primitive.M{"_id": fromAccountID},
			primitive.M{"$set": primitive.M{
				"balance":   newFromBalance.String(),
				"updatedAt": time.Now(),
			}},
		)
		if err != nil {
			return fmt.Errorf("failed to update from account balance: %w", err)
		}

		// 更新收款账户余额
		toBalance, ok := new(big.Float).SetString(toAccount.Balance)
		if !ok {
			return errors.New("invalid to account balance")
		}
		newToBalance := new(big.Float).Add(toBalance, convertedAmount)
		_, err = s.db.Collection((models.Account{}).CollectionName()).UpdateOne(
			sessionCtx,
			primitive.M{"_id": toAccountID},
			primitive.M{"$set": primitive.M{
				"balance":   newToBalance.String(),
				"updatedAt": time.Now(),
			}},
		)
		if err != nil {
			return fmt.Errorf("failed to update to account balance: %w", err)
		}

		// 保存兑换记录
		exchangeID := primitive.NewObjectID()
		exchangeRecord := map[string]interface{}{
			"_id":           exchangeID,
			"fromAccountId": fromAccountID,
			"toAccountId":   toAccountID,
			"amount":        amount,
			"fromCurrency":  fromCurrency,
			"toCurrency":    toCurrency,
			"convertedAmount": convertedAmount.String(),
			"exchangeRate":  exchangeRate.Rate,
			"createdAt":     time.Now(),
			"status":        "completed",
		}
		_, err = s.db.Collection("exchanges").InsertOne(sessionCtx, exchangeRecord)
		if err != nil {
			return fmt.Errorf("failed to create exchange record: %w", err)
		}

		// 创建通知
		notificationService := NewNotificationService()
		notification := models.Notification{
			AgentID:   fromAccount.AgentID,
			Type:      "exchange",
			Message:   fmt.Sprintf("Exchange completed: %s %s converted to %s %s", amount, fromCurrency, convertedAmount.String(), toCurrency),
			RelatedID: exchangeID,
		}
		_, err = notificationService.CreateNotification(sessionCtx, notification)
		if err != nil {
			// 通知创建失败不影响兑换
			fmt.Printf("Failed to create notification: %v\n", err)
		}

		result = exchangeRecord
		return nil
	})

	if err != nil {
		// 如果兑换失败，保存失败记录
		exchangeID := primitive.NewObjectID()
		exchangeRecord := map[string]interface{}{
			"_id":           exchangeID,
			"fromAccountId": fromAccountID,
			"toAccountId":   toAccountID,
			"amount":        amount,
			"fromCurrency":  fromCurrency,
			"toCurrency":    toCurrency,
			"createdAt":     time.Now(),
			"status":        "failed",
			"error":         err.Error(),
		}
		s.db.Collection("exchanges").InsertOne(ctx, exchangeRecord)
		return nil, err
	}

	return result, nil
}

// GetExchange 获取兑换信息
func (s *ExchangeService) GetExchange(ctx context.Context, id primitive.ObjectID) (map[string]interface{}, error) {
	var exchange map[string]interface{}
	err := s.db.Collection("exchanges").FindOne(ctx, primitive.M{"_id": id}).Decode(&exchange)
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange: %w", err)
	}

	return exchange, nil
}