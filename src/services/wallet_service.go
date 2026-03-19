package services

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// WalletService 钱包服务
type WalletService struct {
	blockchainService *BlockchainService
}

// NewWalletService 创建钱包服务实例
func NewWalletService(blockchainService *BlockchainService) *WalletService {
	return &WalletService{
		blockchainService: blockchainService,
	}
}

// GenerateWallet 生成新钱包
func (s *WalletService) GenerateWallet() (string, string, error) {
	// 生成私钥
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate private key: %w", err)
	}

	// 获取私钥字符串
	privateKeyBytes := crypto.FromECDSA(privateKey)
	privateKeyHex := fmt.Sprintf("0x%x", privateKeyBytes)

	// 获取公钥
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return "", "", fmt.Errorf("failed to get public key")
	}

	// 获取地址
	address := crypto.PubkeyToAddress(*publicKeyECDSA)
	addressHex := address.Hex()

	return privateKeyHex, addressHex, nil
}

// GetBalance 获取钱包余额
func (s *WalletService) GetBalance(address string) (*big.Int, error) {
	return s.blockchainService.GetBalance(address)
}

// SignTransaction 签名交易
func (s *WalletService) SignTransaction(privateKeyHex, to string, amount *big.Int) (string, error) {
	// 这里实现交易签名逻辑
	return "signed_tx", nil
}

// ValidateAddress 验证地址格式
func (s *WalletService) ValidateAddress(address string) bool {
	return common.IsHexAddress(address)
}
