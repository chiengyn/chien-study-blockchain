package main

import (
	"context"
	"log"
	"os"

	"github.com/adshao/go-binance/v2"
)

func main() {
	apiKey := os.Getenv("BINANCE_API_KEY")
	if apiKey == "" {
		panic("missing BINANCE_API_KEY")
	}
	secretKey := os.Getenv("BINANCE_SECRET_KEY")
	if secretKey == "" {
		panic("missing BINANCE_SECRET_KEY")
	}

	client := binance.NewClient(apiKey, secretKey)

	coinInfos, err := client.NewGetAllCoinsInfoService().
		Do(context.Background())
	if err != nil {
		log.Fatalf("Get all coins info error: %v", err)
	}

	for _, coinInfo := range coinInfos {
		if coinInfo.Coin != "USDT" {
			continue
		}
		log.Println("===================")
		for _, networks := range coinInfo.NetworkList {
			log.Printf("Network: %s, name: %s\n", networks.Network, networks.Name)
		}
		log.Println("+++++++++++++++++++")
	}

	resp, err := client.NewGetDepositAddressService().
		Coin("USDT").
		Network("BSC").
		Do(context.Background())
	if err != nil {
		log.Fatalf("Get deposit address error: %v", err)
	}

	log.Printf("Address: %s\n", resp.Address)
	log.Printf("Tag: %s\n", resp.Tag)
	log.Printf("Coin: %s\n", resp.Coin)
	log.Printf("URL: %s\n", resp.URL)
}
