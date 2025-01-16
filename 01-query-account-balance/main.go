package main

import (
	"context"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	client, err := ethclient.Dial("https://eth.drpc.org")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("we have a connection")

	account := common.HexToAddress("0x4f82e73edb06d29ff62c91ec8f5ff06571bdeb29")
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Balance=%v, eth=%f\n", balance, toETHValue(balance))

	pendingBalance, err := client.PendingBalanceAt(context.Background(), account)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("PendingBalance=%v, eth=%f\n", pendingBalance, toETHValue(pendingBalance))

	nonce, err := client.NonceAt(context.Background(), account, nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Nonce=%v\n", nonce)

}

func toETHValue(balance *big.Int) *big.Float {
	fBalance := new(big.Float)
	fBalance.SetString(balance.String())
	ethValue := new(big.Float).Quo(fBalance, big.NewFloat(1e18))
	return ethValue
}
