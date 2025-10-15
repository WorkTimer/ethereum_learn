package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

// GetClient 从环境变量创建以太坊客户端连接
func GetClient() (*ethclient.Client, error) {
	// 加载 .env 文件
	err := godotenv.Load("../.env")
	if err != nil {
		return nil, fmt.Errorf("failed to load .env file: %v", err)
	}

	// 从环境变量中读取 Infura URL
	infuraURL := os.Getenv("INFURA_URL")
	if infuraURL == "" {
		return nil, fmt.Errorf("INFURA_URL not found in .env file")
	}

	client, err := ethclient.Dial(infuraURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum node: %v", err)
	}

	fmt.Println("Connected to Ethereum node")
	return client, nil
}

// GetPrivateKeyHex 从 .env 文件读取私钥
func GetPrivateKeyHex() (string, error) {
	// 加载 .env 文件
	err := godotenv.Load("../.env")
	if err != nil {
		return "", fmt.Errorf("failed to load .env file: %v", err)
	}

	// 从环境变量中读取私钥
	privateKey := os.Getenv("PRIVATE_KEY")
	if privateKey == "" {
		return "", fmt.Errorf("PRIVATE_KEY not found in .env file")
	}

	// 移除 0x 前缀（如果有的话）
	privateKey = strings.TrimPrefix(privateKey, "0x")

	// 验证私钥格式
	if len(privateKey) != 64 {
		return "", fmt.Errorf("invalid private key length, expected 64 characters")
	}

	return privateKey, nil
}

// GetContractAddress 从.env文件读取合约地址
func GetContractAddress() (string, error) {
	// 加载 .env 文件
	err := godotenv.Load("../.env")
	if err != nil {
		return "", fmt.Errorf("failed to load .env file: %v", err)
	}

	// 从环境变量中读取合约地址
	contractAddress := os.Getenv("CONTRACT_ADDRESS")
	if contractAddress == "" {
		return "", fmt.Errorf("CONTRACT_ADDRESS not found in .env file")
	}

	// 验证地址格式
	if !common.IsHexAddress(contractAddress) {
		return "", fmt.Errorf("invalid contract address format: %s", contractAddress)
	}

	return contractAddress, nil
}

// DeployCountContract 部署Count智能合约
func DeployCountContract(client *ethclient.Client, privKey *ecdsa.PrivateKey, fromAddress common.Address) (*Count, common.Address, error) {
	// 获取链ID
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to get network ID: %v", err)
	}
	fmt.Printf("Chain ID: %d\n", chainID)

	// 创建认证对象
	auth, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to create transactor: %v", err)
	}

	// 设置gas价格
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to get suggested gas price: %v", err)
	}
	auth.GasPrice = gasPrice
	fmt.Printf("Gas Price: %s\n", gasPrice.String())

	// 设置gas限制
	auth.GasLimit = 3000000 // 3M gas limit for contract deployment
	fmt.Printf("Gas Limit: %d\n", auth.GasLimit)

	// 设置nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to get pending nonce: %v", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	fmt.Printf("Nonce: %d\n", nonce)

	auth.Value = big.NewInt(0)

	// 检查账户余额
	balance, err := client.BalanceAt(context.Background(), fromAddress, nil)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to get account balance: %v", err)
	}
	fmt.Printf("Account balance: %s wei\n", balance.String())

	// 检查是否有足够余额支付gas费用
	gasCost := new(big.Int).Mul(gasPrice, big.NewInt(int64(auth.GasLimit)))
	if balance.Cmp(gasCost) < 0 {
		return nil, common.Address{}, fmt.Errorf("insufficient balance. Required: %s wei, Available: %s wei", gasCost.String(), balance.String())
	}

	// 部署合约
	fmt.Println("Deploying Count contract...")
	address, tx, instance, err := DeployCount(auth, client)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to deploy contract: %v", err)
	}

	fmt.Printf("Contract deployed at address: %s\n", address.Hex())
	fmt.Printf("Transaction hash: %s\n", tx.Hash().String())

	// 等待交易确认
	fmt.Println("Waiting for transaction to be mined...")
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to wait for transaction: %v", err)
	}

	if receipt.Status == 0 {
		return nil, common.Address{}, fmt.Errorf("transaction failed")
	}

	fmt.Println("Contract deployed successfully!")
	return instance, address, nil
}

// InteractWithCountContract 与Count合约交互
func InteractWithCountContract(client *ethclient.Client, instance *Count, privKey *ecdsa.PrivateKey, fromAddress common.Address) error {
	// 读取初始count值
	count, err := instance.Count(&bind.CallOpts{})
	if err != nil {
		return fmt.Errorf("failed to read count: %v", err)
	}
	fmt.Printf("Initial count: %s\n", count.String())

	// 创建认证对象用于increment交易
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get network ID: %v", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		return fmt.Errorf("failed to create transactor: %v", err)
	}

	// 更新nonce用于increment交易
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return fmt.Errorf("failed to get pending nonce for increment: %v", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	fmt.Printf("Updated nonce for increment: %d\n", nonce)

	// 设置gas价格
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get suggested gas price: %v", err)
	}
	auth.GasPrice = gasPrice

	// 调用increment函数
	fmt.Println("Calling increment function...")
	tx, err := instance.Increment(auth)
	if err != nil {
		return fmt.Errorf("failed to call increment: %v", err)
	}

	fmt.Printf("Increment transaction hash: %s\n", tx.Hash().String())

	// 等待increment交易确认
	fmt.Println("Waiting for increment transaction to be mined...")
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		return fmt.Errorf("failed to wait for increment transaction: %v", err)
	}

	if receipt.Status == 0 {
		return fmt.Errorf("increment transaction failed")
	}

	// 再次读取count值
	count, err = instance.Count(&bind.CallOpts{})
	if err != nil {
		return fmt.Errorf("failed to read count after increment: %v", err)
	}
	fmt.Printf("Count after increment: %s\n", count.String())

	return nil
}

func main() {
	// 创建客户端连接
	client, err := GetClient()
	if err != nil {
		fmt.Printf("Error creating client: %v\n", err)
		return
	}
	defer client.Close()

	// 获取私钥
	privateKeyHex, err := GetPrivateKeyHex()
	if err != nil {
		fmt.Printf("Error reading private key: %v\n", err)
		return
	}

	// 解析私钥
	privKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		fmt.Printf("Failed to convert private key to ECDSA: %v\n", err)
		return
	}

	// 获取公钥和地址
	pubKey := privKey.Public()
	pubKeyECDSA, ok := pubKey.(*ecdsa.PublicKey)
	if !ok {
		fmt.Printf("Failed to convert public key to ECDSA\n")
		return
	}
	fromAddress := crypto.PubkeyToAddress(*pubKeyECDSA)
	fmt.Printf("From Address: %s\n", fromAddress.Hex())

	var instance *Count
	var contractAddress common.Address

	// 尝试从.env文件读取已部署的合约地址
	contractAddressStr, err := GetContractAddress()
	if err != nil {
		// 如果没有配置合约地址，则部署新合约
		fmt.Println("No existing contract address found, deploying new contract...")
		instance, contractAddress, err = DeployCountContract(client, privKey, fromAddress)
		if err != nil {
			fmt.Printf("Failed to deploy contract: %v\n", err)
			return
		}
		fmt.Printf("New contract deployed at: %s\n", contractAddress.Hex())
		fmt.Println("Please add this address to your .env file as CONTRACT_ADDRESS for future use.")
	} else {
		// 使用已部署的合约
		fmt.Printf("Using existing contract at: %s\n", contractAddressStr)
		contractAddress = common.HexToAddress(contractAddressStr)

		// 创建合约实例
		instance, err = NewCount(contractAddress, client)
		if err != nil {
			fmt.Printf("Failed to create contract instance: %v\n", err)
			return
		}
	}

	// 与合约交互
	err = InteractWithCountContract(client, instance, privKey, fromAddress)
	if err != nil {
		fmt.Printf("Failed to interact with contract: %v\n", err)
		return
	}

	fmt.Printf("Contract address: %s\n", contractAddress.Hex())
	fmt.Println("All operations completed successfully!")
}
