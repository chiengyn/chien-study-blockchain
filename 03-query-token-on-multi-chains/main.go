package main

import (
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	account := common.HexToAddress("0x4f82e73edb06d29ff62c91ec8f5ff06571bdeb29")

	bscNodeRPCAddress := "https://bsc-pokt.nodies.app"
	usdtTokenAddrOnBSC := common.HexToAddress("0x55d398326f99059ff775485246999027b3197955")

	balance, err := getBalance(bscNodeRPCAddress, usdtTokenAddrOnBSC, account)
	if err != nil {
		log.Fatalf("Failed to get balance: %v", err)
		return
	}

	log.Printf("BSC Chain: USDT balance=%v", balance)

	avalancheNodeRPCAddress := "https://avalanche.drpc.org"
	usdtTokenAddrOnAvalanche := common.HexToAddress("0x9702230a8ea53601f5cd2dc00fdbc13d4df4a8c7")

	balance, err = getBalance(avalancheNodeRPCAddress, usdtTokenAddrOnAvalanche, account)
	if err != nil {
		log.Fatalf("Failed to get balance: %v", err)
		return
	}

	log.Printf("Avalanche Chain: USDT balance=%v", balance)
}

func getBalance(nodeRPCAddress string, tokenAddr common.Address, account common.Address) (*big.Int, error) {
	client, err := ethclient.Dial(nodeRPCAddress)
	if err != nil {
		return nil, fmt.Errorf("dialing to the node: %w", err)
	}
	token, err := NewMain(tokenAddr, client)
	if err != nil {
		return nil, fmt.Errorf("creating new token: %w", err)
	}

	balance, err := token.BalanceOf(&bind.CallOpts{}, account)
	if err != nil {
		return nil, fmt.Errorf("getting balance: %w", err)
	}

	return balance, nil
}
