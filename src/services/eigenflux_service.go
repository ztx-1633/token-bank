package services

import (
	"context"
	"fmt"
	"time"
	"token-bank/src/eigenflux"
	"token-bank/src/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// EigenFluxService EigenFlux服务
type EigenFluxService struct {
	client         *eigenflux.Client
	transactionService *TransactionService
}

// NewEigenFluxService 创建EigenFlux服务实例
func NewEigenFluxService(baseURL, apiKey string) *EigenFluxService {
	return &EigenFluxService{
		client:         eigenflux.NewClient(baseURL, apiKey),
		transactionService: NewTransactionService(),
	}
}

// ProcessTokenTransfer 处理跨代理的token转移
func (s *EigenFluxService) ProcessTokenTransfer(ctx context.Context, sender, recipient string, amount, tokenType string) error {
	// 创建交易消息
	message := eigenflux.Message{
		Type:      "token_transfer",
		Sender:    sender,
		Recipient: recipient,
		Content: map[string]interface{}{
			"amount":    amount,
			"tokenType": tokenType,
			"timestamp": time.Now(),
		},
	}

	// 发送消息到EigenFlux
	resp, err := s.client.SendMessage(message)
	if err != nil {
		return fmt.Errorf("failed to send token transfer message: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("failed to process token transfer: %s", resp.Message)
	}

	return nil
}

// HandleIncomingMessage 处理来自EigenFlux的消息
func (s *EigenFluxService) HandleIncomingMessage(ctx context.Context, message eigenflux.Message) error {
	switch message.Type {
	case "token_transfer":
		return s.handleTokenTransfer(ctx, message)
	case "transaction_status":
		return s.handleTransactionStatus(ctx, message)
	case "balance_inquiry":
		return s.handleBalanceInquiry(ctx, message)
	default:
		return fmt.Errorf("unknown message type: %s", message.Type)
	}
}

// handleTokenTransfer 处理token转移消息
func (s *EigenFluxService) handleTokenTransfer(ctx context.Context, message eigenflux.Message) error {
	// 解析消息内容
	amount, ok := message.Content["amount"].(string)
	if !ok {
		return fmt.Errorf("invalid amount in message")
	}

	tokenType, ok := message.Content["tokenType"].(string)
	if !ok {
		return fmt.Errorf("invalid tokenType in message")
	}

	// 创建交易记录
	transaction := models.Transaction{
		FromAccountID: primitive.NewObjectID(), // 这里需要根据实际情况获取账户ID
		ToAccountID:   primitive.NewObjectID(), // 这里需要根据实际情况获取账户ID
		Amount:        amount,
		TokenType:     tokenType,
		Status:        "pending",
		Metadata: map[string]interface{}{
			"eigenflux_message_id": message.ID,
			"sender":               message.Sender,
			"recipient":            message.Recipient,
		},
	}

	// 处理交易
	_, err := s.transactionService.CreateTransaction(ctx, transaction)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	// 发送交易状态更新
	return s.sendTransactionStatus(message.Sender, transaction.ID.Hex(), "completed")
}

// handleTransactionStatus 处理交易状态消息
func (s *EigenFluxService) handleTransactionStatus(ctx context.Context, message eigenflux.Message) error {
	// 解析消息内容
	transactionID, ok := message.Content["transactionId"].(string)
	if !ok {
		return fmt.Errorf("invalid transactionId in message")
	}

	status, ok := message.Content["status"].(string)
	if !ok {
		return fmt.Errorf("invalid status in message")
	}

	// 更新交易状态
	// 这里需要根据实际情况实现交易状态更新逻辑

	return nil
}

// handleBalanceInquiry 处理余额查询消息
func (s *EigenFluxService) handleBalanceInquiry(ctx context.Context, message eigenflux.Message) error {
	// 解析消息内容
	accountID, ok := message.Content["accountId"].(string)
	if !ok {
		return fmt.Errorf("invalid accountId in message")
	}

	tokenType, ok := message.Content["tokenType"].(string)
	if !ok {
		return fmt.Errorf("invalid tokenType in message")
	}

	// 查询余额
	// 这里需要根据实际情况实现余额查询逻辑

	// 发送余额查询结果
	balance := "0" // 这里需要根据实际查询结果设置
	return s.sendBalanceResponse(message.Sender, accountID, tokenType, balance)
}

// sendTransactionStatus 发送交易状态更新
func (s *EigenFluxService) sendTransactionStatus(recipient, transactionID, status string) error {
	message := eigenflux.Message{
		Type:      "transaction_status",
		Sender:    "token-bank",
		Recipient: recipient,
		Content: map[string]interface{}{
			"transactionId": transactionID,
			"status":       status,
			"timestamp":    time.Now(),
		},
	}

	_, err := s.client.SendMessage(message)
	return err
}

// sendBalanceResponse 发送余额查询结果
func (s *EigenFluxService) sendBalanceResponse(recipient, accountID, tokenType, balance string) error {
	message := eigenflux.Message{
		Type:      "balance_response",
		Sender:    "token-bank",
		Recipient: recipient,
		Content: map[string]interface{}{
			"accountId": accountID,
			"tokenType": tokenType,
			"balance":   balance,
			"timestamp": time.Now(),
		},
	}

	_, err := s.client.SendMessage(message)
	return err
}

// BroadcastTransaction 广播交易信息
func (s *EigenFluxService) BroadcastTransaction(transaction models.Transaction) error {
	message := eigenflux.Message{
		Type:      "transaction_broadcast",
		Sender:    "token-bank",
		Content: map[string]interface{}{
			"transactionId": transaction.TransactionID,
			"amount":        transaction.Amount,
			"tokenType":     transaction.TokenType,
			"status":        transaction.Status,
			"timestamp":     transaction.CreatedAt,
		},
	}

	_, err := s.client.BroadcastMessage(message)
	return err
}
