package services

import (
	"context"
	"fmt"
	"math/big"
	"token-bank/src/config"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// BlockchainService 区块链服务
type BlockchainService struct {
	client *ethclient.Client
	config *config.BlockchainConfig
}

// NewBlockchainService 创建区块链服务实例
func NewBlockchainService() (*BlockchainService, error) {
	cfg := config.GetBlockchainConfig()
	client, err := ethclient.Dial(cfg.NetworkURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to blockchain: %w", err)
	}

	return &BlockchainService{
		client: client,
		config: cfg,
	}, nil
}

// GetBalance 获取地址余额
func (s *BlockchainService) GetBalance(address string) (*big.Int, error) {
	addr := common.HexToAddress(address)
	balance, err := s.client.BalanceAt(context.Background(), addr, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}
	return balance, nil
}

// SendTransaction 发送交易
func (s *BlockchainService) SendTransaction(from, to string, amount *big.Int) (string, error) {
	// 这里实现交易发送逻辑
	// 包括签名、广播等步骤
	return "tx_hash", nil
}

// DeployContract 部署合约
func (s *BlockchainService) DeployContract(initialSupply *big.Int) (string, error) {
	// 这里实现合约部署逻辑
	return "contract_address", nil
}

// CallContract 调用合约方法
func (s *BlockchainService) CallContract(method string, params ...interface{}) (interface{}, error) {
	// 这里实现合约方法调用逻辑
	return nil, nil
}
