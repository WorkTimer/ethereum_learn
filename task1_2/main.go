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

// GetClient creates Ethereum client connection from environment variables
func GetClient() (*ethclient.Client, error) {
	// Load .env file
	err := godotenv.Load("../.env")
	if err != nil {
		return nil, fmt.Errorf("failed to load .env file: %v", err)
	}

	// Read Infura URL from environment variables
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

// GetPrivateKeyHex reads private key from .env file
func GetPrivateKeyHex() (string, error) {
	// Load .env file
	err := godotenv.Load("../.env")
	if err != nil {
		return "", fmt.Errorf("failed to load .env file: %v", err)
	}

	// Read private key from environment variables
	privateKey := os.Getenv("PRIVATE_KEY")
	if privateKey == "" {
		return "", fmt.Errorf("PRIVATE_KEY not found in .env file")
	}

	// Remove 0x prefix if present
	privateKey = strings.TrimPrefix(privateKey, "0x")

	// Validate private key format
	if len(privateKey) != 64 {
		return "", fmt.Errorf("invalid private key length, expected 64 characters")
	}

	return privateKey, nil
}

// GetContractAddress reads contract address from .env file
func GetContractAddress() (string, error) {
	// Load .env file
	err := godotenv.Load("../.env")
	if err != nil {
		return "", fmt.Errorf("failed to load .env file: %v", err)
	}

	// Read contract address from environment variables
	contractAddress := os.Getenv("CONTRACT_ADDRESS")
	if contractAddress == "" {
		return "", fmt.Errorf("CONTRACT_ADDRESS not found in .env file")
	}

	// Validate address format
	if !common.IsHexAddress(contractAddress) {
		return "", fmt.Errorf("invalid contract address format: %s", contractAddress)
	}

	return contractAddress, nil
}

// DeployCountContract deploys Count smart contract
func DeployCountContract(client *ethclient.Client, privKey *ecdsa.PrivateKey, fromAddress common.Address) (*Count, common.Address, error) {
	// Get chain ID
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to get network ID: %v", err)
	}
	fmt.Printf("Chain ID: %d\n", chainID)

	// Create authentication object
	auth, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to create transactor: %v", err)
	}

	// Set gas price
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to get suggested gas price: %v", err)
	}
	auth.GasPrice = gasPrice
	fmt.Printf("Gas Price: %s\n", gasPrice.String())

	// Set gas limit
	auth.GasLimit = 3000000 // 3M gas limit for contract deployment
	fmt.Printf("Gas Limit: %d\n", auth.GasLimit)

	// Set nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to get pending nonce: %v", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	fmt.Printf("Nonce: %d\n", nonce)

	auth.Value = big.NewInt(0)

	// Check account balance
	balance, err := client.BalanceAt(context.Background(), fromAddress, nil)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to get account balance: %v", err)
	}
	fmt.Printf("Account balance: %s wei\n", balance.String())

	// Check if there is sufficient balance to pay gas fees
	gasCost := new(big.Int).Mul(gasPrice, big.NewInt(int64(auth.GasLimit)))
	if balance.Cmp(gasCost) < 0 {
		return nil, common.Address{}, fmt.Errorf("insufficient balance. Required: %s wei, Available: %s wei", gasCost.String(), balance.String())
	}

	// Deploy contract
	fmt.Println("Deploying Count contract...")
	address, tx, instance, err := DeployCount(auth, client)
	if err != nil {
		return nil, common.Address{}, fmt.Errorf("failed to deploy contract: %v", err)
	}

	fmt.Printf("Contract deployed at address: %s\n", address.Hex())
	fmt.Printf("Transaction hash: %s\n", tx.Hash().String())

	// Wait for transaction confirmation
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

// InteractWithCountContract interacts with Count contract
func InteractWithCountContract(client *ethclient.Client, instance *Count, privKey *ecdsa.PrivateKey, fromAddress common.Address) error {
	// Read initial count value
	count, err := instance.Count(&bind.CallOpts{})
	if err != nil {
		return fmt.Errorf("failed to read count: %v", err)
	}
	fmt.Printf("Initial count: %s\n", count.String())

	// Create authentication object for increment transaction
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get network ID: %v", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		return fmt.Errorf("failed to create transactor: %v", err)
	}

	// Update nonce for increment transaction
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return fmt.Errorf("failed to get pending nonce for increment: %v", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	fmt.Printf("Updated nonce for increment: %d\n", nonce)

	// Set gas price
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get suggested gas price: %v", err)
	}
	auth.GasPrice = gasPrice

	// Call increment function
	fmt.Println("Calling increment function...")
	tx, err := instance.Increment(auth)
	if err != nil {
		return fmt.Errorf("failed to call increment: %v", err)
	}

	fmt.Printf("Increment transaction hash: %s\n", tx.Hash().String())

	// Wait for increment transaction confirmation
	fmt.Println("Waiting for increment transaction to be mined...")
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		return fmt.Errorf("failed to wait for increment transaction: %v", err)
	}

	if receipt.Status == 0 {
		return fmt.Errorf("increment transaction failed")
	}

	// Read count value again
	count, err = instance.Count(&bind.CallOpts{})
	if err != nil {
		return fmt.Errorf("failed to read count after increment: %v", err)
	}
	fmt.Printf("Count after increment: %s\n", count.String())

	return nil
}

func main() {
	// Create client connection
	client, err := GetClient()
	if err != nil {
		fmt.Printf("Error creating client: %v\n", err)
		return
	}
	defer client.Close()

	// Get private key
	privateKeyHex, err := GetPrivateKeyHex()
	if err != nil {
		fmt.Printf("Error reading private key: %v\n", err)
		return
	}

	// Parse private key
	privKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		fmt.Printf("Failed to convert private key to ECDSA: %v\n", err)
		return
	}

	// Get public key and address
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

	// Try to read deployed contract address from .env file
	contractAddressStr, err := GetContractAddress()
	if err != nil {
		// If no contract address is configured, deploy a new contract
		fmt.Println("No existing contract address found, deploying new contract...")
		instance, contractAddress, err = DeployCountContract(client, privKey, fromAddress)
		if err != nil {
			fmt.Printf("Failed to deploy contract: %v\n", err)
			return
		}
		fmt.Printf("New contract deployed at: %s\n", contractAddress.Hex())
		fmt.Println("Please add this address to your .env file as CONTRACT_ADDRESS for future use.")
	} else {
		// Use existing deployed contract
		fmt.Printf("Using existing contract at: %s\n", contractAddressStr)
		contractAddress = common.HexToAddress(contractAddressStr)

		// Create contract instance
		instance, err = NewCount(contractAddress, client)
		if err != nil {
			fmt.Printf("Failed to create contract instance: %v\n", err)
			return
		}
	}

	// Interact with contract
	err = InteractWithCountContract(client, instance, privKey, fromAddress)
	if err != nil {
		fmt.Printf("Failed to interact with contract: %v\n", err)
		return
	}

	fmt.Printf("Contract address: %s\n", contractAddress.Hex())
	fmt.Println("All operations completed successfully!")
}
