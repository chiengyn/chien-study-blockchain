package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"go.uber.org/zap"

	"github.com/KyberNetwork/chien-study-blockchain/04-build-a-swap-transaction/kyberswap"
)

var (
	NativeTokenAddress        = common.HexToAddress("0xeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee")
	NativeTokenDecimals int64 = 18
	chainID                   = big.NewInt(1)
	chainName                 = "ethereum"
	// maxAllowance max(uint256).
	maxAllowance, _ = big.NewInt(0).SetString(
		"115792089237316195423570985008687907853269984665640564039457584007913129639935", 10)
	privateKey *ecdsa.PrivateKey = nil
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

	getRouteResp, err := ksClient.GetRoute(context.Background(), chainName, q)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Route summary: %+v\n", getRouteResp.Data.RouteSummary)

	// Build route
	account := common.HexToAddress("0x4f82e73edb06d29ff62c91ec8f5ff06571bdeb29")
	buildResp, err := ksClient.BuildRoute(context.Background(), chainName, kyberswap.BuildRouteRequest{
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

	// Calculate estimated gas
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

	gas := estimatedGas * 4 / 3 // 33% buffer

	nonce, err := ethClient.NonceAt(context.Background(), account, nil)
	if err != nil {
		log.Fatal(err)
	}

	// Approve
	erc, err := NewMain(account, ethClient)
	if err != nil {
		log.Fatal(err)
	}

	keyedTrasactor, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}
	keyedTrasactor.Nonce = big.NewInt(int64(nonce))
	keyedTrasactor.GasPrice = suggestGasPrice

	approvedTX, err := erc.Approve(keyedTrasactor, routerAddr, maxAllowance)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Approve tx: %v\n", approvedTX.Hash().Hex())
	// Build transaction

	rawTx := types.DynamicFeeTx{
		Nonce:     nonce + 1, // because have approve transaction
		GasTipCap: suggestGasTipCap,
		GasFeeCap: suggestGasPrice,
		Gas:       gas,
		To:        &routerAddr,
		Data:      decodedData,
	}

	// Sign transaction
	tx := types.NewTx(&rawTx)
	signer := types.NewLondonSigner(chainID)
	signTx, err := types.SignTx(tx, signer, privateKey) // Not have private key
	if err != nil {
		log.Fatal(err)
	}

	// Send transaction
	if err := ethClient.SendTransaction(context.Background(), signTx); err != nil {
		log.Fatal(err)
	}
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
