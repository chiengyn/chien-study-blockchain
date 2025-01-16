package main

import (
	"log"

	"github.com/KyberNetwork/chien-study-blockchain/07-arbitrum-calculate-gas-price/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	ethClient, err := ethclient.Dial("https://arbitrum.llamarpc.com")
	if err != nil {
		log.Fatal(err)
	}

	abiClient, err := abi.NewAbi(common.HexToAddress("0x000000000000000000000000000000000000006C"), ethClient)
	if err != nil {
		log.Fatal(err)
	}

	// Get the gas price
	l2, l1, s, base, congestion, total, err := abiClient.GetPricesInWei(nil)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("L2=%v, L1=%v, S=%v, Base=%v, Congestion=%v, Total=%v", l2, l1, s, base, congestion, total)
}
