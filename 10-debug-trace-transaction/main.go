package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

var (
	rpcURL = "https://eth.drpc.org" // Ethereum Mainnet
)

func main() {
	ethClient, err := ethclient.Dial(rpcURL)
	panicIfErr(err)

	txHash := common.HexToHash("0xad769baea429cda0f471d508abe7dd7541b524b1779f624f5fbf0e6f71f1e7a2")

	tracerConfig := map[string]interface{}{
		"tracer": "callTracer",
		"tracerConfig": map[string]interface{}{
			"onlyTopCall": false,
			"withLog":     false,
		},
	}

	var data CallFrame
	err = ethClient.Client().CallContext(
		context.Background(),
		&data,
		"debug_traceTransaction",
		txHash,
		tracerConfig,
	)
	panicIfErr(err)

	b, err := json.MarshalIndent(data, "", "\t")
	panicIfErr(err)
	fmt.Println(string(b))
}

func panicIfErr(err error) {
	if err != nil {
		panic(err)
	}
}
