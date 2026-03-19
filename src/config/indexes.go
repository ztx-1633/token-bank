package config

import (
	"context"
	"log"
	"token-bank/src/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// InitIndexes 初始化数据库索引
func InitIndexes() error {
	ctx := context.Background()
	db := DB.Database("token-bank")

	// 智能体索引
	if err := createAgentIndexes(ctx, db.Collection((models.Agent{}).CollectionName())); err != nil {
		return err
	}

	// 账户索引
	if err := createAccountIndexes(ctx, db.Collection((models.Account{}).CollectionName())); err != nil {
		return err
	}

	// 交易索引
	if err := createTransactionIndexes(ctx, db.Collection((models.Transaction{}).CollectionName())); err != nil {
		return err
	}

	// 汇率索引
	if err := createExchangeRateIndexes(ctx, db.Collection((models.ExchangeRate{}).CollectionName())); err != nil {
		return err
	}

	// 任务项目索引
	if err := createTaskProjectIndexes(ctx, db.Collection((models.TaskProject{}).CollectionName())); err != nil {
		return err
	}

	// 通知索引
	if err := createNotificationIndexes(ctx, db.Collection((models.Notification{}).CollectionName())); err != nil {
		return err
	}

	log.Println("All indexes created successfully")
	return nil
}

// 创建智能体索引
func createAgentIndexes(ctx context.Context, collection interface {
	CreateIndex(ctx context.Context, keys interface{}, opts ...*options.IndexOptions) (string, error)
}) error {
	// 在name字段上创建索引
	_, err := collection.CreateIndex(ctx, bson.D{{"name", 1}})
	if err != nil {
		return err
	}

	// 在type字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"type", 1}})
	if err != nil {
		return err
	}

	return nil
}

// 创建账户索引
func createAccountIndexes(ctx context.Context, collection interface {
	CreateIndex(ctx context.Context, keys interface{}, opts ...*options.IndexOptions) (string, error)
}) error {
	// 在agentId字段上创建索引
	_, err := collection.CreateIndex(ctx, bson.D{{"agentId", 1}})
	if err != nil {
		return err
	}

	// 在tokenType字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"tokenType", 1}})
	if err != nil {
		return err
	}

	// 在updatedAt字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"updatedAt", 1}})
	if err != nil {
		return err
	}

	// 创建复合索引：agentId + tokenType
	_, err = collection.CreateIndex(ctx, bson.D{{"agentId", 1}, {"tokenType", 1}})
	if err != nil {
		return err
	}

	return nil
}

// 创建交易索引
func createTransactionIndexes(ctx context.Context, collection interface {
	CreateIndex(ctx context.Context, keys interface{}, opts ...*options.IndexOptions) (string, error)
}) error {
	// 在fromAccountId字段上创建索引
	_, err := collection.CreateIndex(ctx, bson.D{{"fromAccountId", 1}})
	if err != nil {
		return err
	}

	// 在toAccountId字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"toAccountId", 1}})
	if err != nil {
		return err
	}

	// 在tokenType字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"tokenType", 1}})
	if err != nil {
		return err
	}

	// 在status字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"status", 1}})
	if err != nil {
		return err
	}

	// 在createdAt字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"createdAt", 1}})
	if err != nil {
		return err
	}

	// 在transactionId字段上创建唯一索引
	_, err = collection.CreateIndex(ctx, bson.D{{"transactionId", 1}}, options.Index().SetUnique(true))
	if err != nil {
		return err
	}

	// 创建复合索引：fromAccountId + createdAt
	_, err = collection.CreateIndex(ctx, bson.D{{"fromAccountId", 1}, {"createdAt", -1}})
	if err != nil {
		return err
	}

	// 创建复合索引：toAccountId + createdAt
	_, err = collection.CreateIndex(ctx, bson.D{{"toAccountId", 1}, {"createdAt", -1}})
	if err != nil {
		return err
	}

	return nil
}

// 创建汇率索引
func createExchangeRateIndexes(ctx context.Context, collection interface {
	CreateIndex(ctx context.Context, keys interface{}, opts ...*options.IndexOptions) (string, error)
}) error {
	// 创建复合索引：baseCurrency + targetCurrency
	_, err := collection.CreateIndex(ctx, bson.D{{"baseCurrency", 1}, {"targetCurrency", 1}})
	if err != nil {
		return err
	}

	// 在effectiveDate字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"effectiveDate", 1}})
	if err != nil {
		return err
	}

	return nil
}

// 创建任务项目索引
func createTaskProjectIndexes(ctx context.Context, collection interface {
	CreateIndex(ctx context.Context, keys interface{}, opts ...*options.IndexOptions) (string, error)
}) error {
	// 在name字段上创建索引
	_, err := collection.CreateIndex(ctx, bson.D{{"name", 1}})
	if err != nil {
		return err
	}

	// 在status字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"status", 1}})
	if err != nil {
		return err
	}

	return nil
}

// 创建通知索引
func createNotificationIndexes(ctx context.Context, collection interface {
	CreateIndex(ctx context.Context, keys interface{}, opts ...*options.IndexOptions) (string, error)
}) error {
	// 在agentId字段上创建索引
	_, err := collection.CreateIndex(ctx, bson.D{{"agentId", 1}})
	if err != nil {
		return err
	}

	// 在type字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"type", 1}})
	if err != nil {
		return err
	}

	// 在isRead字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"isRead", 1}})
	if err != nil {
		return err
	}

	// 在createdAt字段上创建索引
	_, err = collection.CreateIndex(ctx, bson.D{{"createdAt", -1}})
	if err != nil {
		return err
	}

	// 创建复合索引：agentId + isRead + createdAt
	_, err = collection.CreateIndex(ctx, bson.D{{"agentId", 1}, {"isRead", 1}, {"createdAt", -1}})
	if err != nil {
		return err
	}

	return nil
}