package config

import (
	"log"
	"os"
)

// BlockchainConfig 区块链配置
type BlockchainConfig struct {
	NetworkURL string
	PrivateKey string
	ContractAddress string
	GasLimit uint64
	GasPrice string
}

// GetBlockchainConfig 获取区块链配置
func GetBlockchainConfig() *BlockchainConfig {
	return &BlockchainConfig{
		NetworkURL: getEnv("BLOCKCHAIN_NETWORK_URL", "http://localhost:8545"),
		PrivateKey: getEnv("BLOCKCHAIN_PRIVATE_KEY", ""),
		ContractAddress: getEnv("BLOCKCHAIN_CONTRACT_ADDRESS", ""),
		GasLimit: 21000,
		GasPrice: getEnv("BLOCKCHAIN_GAS_PRICE", "10000000000"),
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// InitBlockchain 初始化区块链连接
func InitBlockchain() error {
	config := GetBlockchainConfig()
	log.Printf("Blockchain network URL: %s", config.NetworkURL)
	log.Printf("Contract address: %s", config.ContractAddress)
	// 这里可以添加区块链连接测试
	return nil
}
