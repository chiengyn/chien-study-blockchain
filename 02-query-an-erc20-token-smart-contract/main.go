package main

import (
	"log"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	client, err := ethclient.Dial("https://cloudflare-eth.com")
	if err != nil {
		log.Fatal(err)
	}

	account := common.HexToAddress("0x4f82e73edb06d29ff62c91ec8f5ff06571bdeb29")

	usdtTokenAddr := common.HexToAddress("0xdac17f958d2ee523a2206206994597c13d831ec7")
	usdtToken, err := NewMain(usdtTokenAddr, client)
	if err != nil {
		log.Fatal(err)
	}

	balance, err := usdtToken.BalanceOf(&bind.CallOpts{}, account)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("USDT balance=%v\n", balance)

	usdcTokenAddr := common.HexToAddress("0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48")
	usdcToken, err := NewMain(usdcTokenAddr, client)
	if err != nil {
		log.Fatal(err)
	}

	balance, err = usdcToken.BalanceOf(&bind.CallOpts{}, account)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("USDC balance=%v\n", balance)
}
