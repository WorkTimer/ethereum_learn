package task11

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

func GetBlockInfo(client *ethclient.Client, blockNumber *big.Int) error {
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		return err
	}
	fmt.Printf("Block: %s\n", block.Number().String())
	fmt.Printf("Block: %s\n", block.Hash().String())
	fmt.Printf("TimeUnix: %d\n", block.Time())
	fmt.Printf("Transactions: %d\n", len(block.Transactions()))

	return nil
}

func SendTransaction(client *ethclient.Client, privateKeyHex string) {
	privKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		fmt.Printf("Failed to convert private key to ECDSA: %v\n", err)
		return
	}
	pubKey := privKey.Public()
	pubKeyECDSA, ok := pubKey.(*ecdsa.PublicKey)
	if !ok {
		fmt.Printf("Failed to convert public key to ECDSA: %v\n", err)
		return
	}
	fromAddress := crypto.PubkeyToAddress(*pubKeyECDSA)
	fmt.Printf("From Address: %s\n", fromAddress.Hex())

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		fmt.Printf("Failed to get pending nonce: %v\n", err)
		return
	}
	fmt.Printf("Nonce: %d\n", nonce)
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		fmt.Printf("Failed to get suggested gas price: %v\n", err)
		return
	}
	fmt.Printf("Gas Price: %s\n", gasPrice.String())

	toAddress := common.HexToAddress("0x65821B4447EE6d3Be375378B4f6AcB3E05F3a10f")
	fmt.Printf("To Address: %s\n", toAddress.Hex())
	amount := big.NewInt(1_000_000_000_000_000_000) // 1 ETH
	ethAmount := new(big.Float).SetInt(amount)
	ethAmount.Quo(ethAmount, big.NewFloat(1e18)) // Convert to ETH unit
	fmt.Printf("Amount: %s ETH\n", ethAmount.Text('f', 6))
	gasLimit, err := client.EstimateGas(context.Background(), ethereum.CallMsg{
		From:  fromAddress,
		To:    &toAddress,
		Value: amount,
		Data:  nil,
	})
	if err != nil {
		fmt.Printf("Failed to estimate gas: %v\n", err)
		return
	}
	fmt.Printf("Gas Limit: %d\n", gasLimit)

	tx := types.NewTransaction(nonce, toAddress, amount, gasPrice.Uint64(), big.NewInt(int64(gasLimit)), nil)
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		fmt.Printf("Failed to get network ID: %v\n", err)
		return
	}
	fmt.Printf("Chain ID: %d\n", chainID)
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privKey)
	if err != nil {
		fmt.Printf("Failed to sign transaction: %v\n", err)
		return
	}
	fmt.Printf("Signed Transaction: %s\n", signedTx.Hash().String())

	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		fmt.Printf("Failed to send transaction: %v\n", err)
		return
	}
	fmt.Printf("Transaction sent: %s\n", signedTx.Hash().String())

}

func GetPrivateKeyHex() (string, error) {
	err := godotenv.Load("../.env")
	if err != nil {
		return "", fmt.Errorf("failed to load .env file: %v", err)
	}

	privateKey := os.Getenv("PRIVATE_KEY")
	if privateKey == "" {
		return "", fmt.Errorf("PRIVATE_KEY not found in .env file")
	}

	privateKey = strings.TrimPrefix(privateKey, "0x")

	if len(privateKey) != 64 {
		return "", fmt.Errorf("invalid private key length, expected 64 characters")
	}

	_, err = hex.DecodeString(privateKey)
	if err != nil {
		return "", fmt.Errorf("invalid private key format: %v", err)
	}

	return privateKey, nil
}

func GetClient() (*ethclient.Client, error) {
	err := godotenv.Load("../.env")
	if err != nil {
		return nil, fmt.Errorf("failed to load .env file: %v", err)
	}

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

func main() {
	client, err := GetClient()
	if err != nil {
		fmt.Printf("Error creating client: %v\n", err)
		return
	}

	blockNumber := big.NewInt(9406613)
	err = GetBlockInfo(client, blockNumber)
	if err != nil {
		fmt.Printf("Failed to get block info: %v\n", err)
		return
	}

	privateKeyHex, err := GetPrivateKeyHex()
	if err != nil {
		fmt.Printf("Error reading private key: %v\n", err)
		return
	}

	SendTransaction(client, privateKeyHex)

}
