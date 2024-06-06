package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/ethclient"
	"go.uber.org/zap"

	"github.com/KyberNetwork/chien-study-blockchain/04-build-a-swap-transaction/kyberswap"
)

var (
	NativeTokenAddress        = common.HexToAddress("0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee")
	NativeTokenDecimals int64 = 18
)

func main() {

	httpClient := &http.Client{
		Timeout: time.Second * 30,
		Transport: &http.Transport{
			IdleConnTimeout:       time.Second * 120,
			ResponseHeaderTimeout: time.Second * 10,
		},
	}

	ksClient := kyberswap.New(context.Background(), zap.S(), httpClient, "https://aggregator-api.kyberswap.com")

	// Get route
	q := kyberswap.GetRouteQueries{
		TokenIn:  "0x6abaf438f098f75c5892e1fabf08b1896c805967", // BLOOD
		AmountIn: FloatToWei(360_000, 9).String(),
		TokenOut: NativeTokenAddress.String(),
	}

	getRouteResp, err := ksClient.GetRoute(context.Background(), "ethereum", q)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Route summary: %+v\n", getRouteResp.Data.RouteSummary)

	// Build route

	account := common.HexToAddress("0x4f82e73edb06d29ff62c91ec8f5ff06571bdeb29")
	buildResp, err := ksClient.BuildRoute(context.Background(), "ethereum", kyberswap.BuildRouteRequest{
		RouteSummary:      getRouteResp.Data.RouteSummary,
		Sender:            account.String(),
		Recipient:         account.String(),
		SlippageTolerance: 50,   // 0.5%
		SkipSimulateTx:    true, // this field is not in https://docs.kyberswap.com/kyberswap-solutions/kyberswap-aggregator/aggregator-api-specification/evm-swaps
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Build route response: %+v\n", buildResp)
	routerAddr := common.HexToAddress(buildResp.Data.RouterAddress)

	// Caclulate estimated gas
	ethClient, err := ethclient.Dial("https://eth.llamarpc.com")
	if err != nil {
		log.Fatal(err)
	}

	suggestGasPrice, err := ethClient.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	suggestGasTipCap, err := ethClient.SuggestGasTipCap(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	decodedData, err := hexutil.Decode(buildResp.Data.Data)
	if err != nil {
		log.Fatal(err)
	}

	callMsg := ethereum.CallMsg{
		From:      account,
		To:        &routerAddr,
		GasFeeCap: suggestGasPrice,
		GasTipCap: suggestGasTipCap,
		Data:      decodedData,
	}

	estimatedGas, err := ethClient.EstimateGas(context.Background(), callMsg)
	if err != nil {
		log.Fatal("Failed to estimate gas", zap.Error(err))
	}

	fmt.Printf("Estimated gas: %v\n", estimatedGas)
}

func FloatToWei(amount float64, decimals int64) *big.Int {
	weiFloat := big.NewFloat(amount)
	decimalsBigFloat := big.NewFloat(0).SetInt(Exp10(decimals))
	amountBig := new(big.Float).Mul(weiFloat, decimalsBigFloat)
	r, _ := amountBig.Int(nil)

	return r
}

const (
	expBase = 10
)

// Exp10 ...
func Exp10(n int64) *big.Int {
	return new(big.Int).Exp(big.NewInt(expBase), big.NewInt(n), nil)
}
