package kyberswap

import (
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"go.uber.org/atomic"
)

const (
	PublicBaseURL     = "https://aggregator-api.kyberswap.com"
	PublicMetaBaseURL = "https://meta-aggregator-api.kyberswap.com"
	oauthURL          = "https://oauth-api.kyberswap.com/oauth2/token"
)

const (
	// Contact @tiendv89 to whitelist the caller.
	SourceTrading = "trading"
)

type auth struct {
	// read only
	enable       bool
	clientID     string
	clientSecret string

	// data
	accessToken *atomic.String
}

// https://docs.kyberswap.com/kyberswap-solutions/kyberswap-aggregator/aggregator-api-specification/evm-swaps

type GetRouteQueries struct {
	FeeReceiver     string `url:"feeReceiver,omitempty"`
	IsInBps         bool   `url:"isInBps,omitempty"`
	ChargeFeeBy     string `url:"chargeFeeBy,omitempty"`
	FeeAmount       string `url:"feeAmount,omitempty"`
	GasPrice        string `url:"gasPrice,omitempty"`
	GasInclude      bool   `url:"gasInclude,omitempty"`
	ExcludedSources string `url:"excludedSources,omitempty"`
	IncludedSources string `url:"includedSources,omitempty"`
	SaveGas         bool   `url:"saveGas,omitempty"`
	Source          string `url:"source,omitempty"`
	// required
	AmountIn string `url:"amountIn"`
	// required
	TokenOut string `url:"tokenOut"`
	// required
	TokenIn string `url:"tokenIn"`
}

func (q *GetRouteQueries) Validate() error {
	if len(q.TokenIn) == 0 {
		return errors.New("empty token in")
	}
	if len(q.TokenOut) == 0 {
		return errors.New("empty token out")
	}
	if len(q.AmountIn) == 0 {
		return errors.New("empty amount in")
	}

	if bigAmountIn, _ := new(big.Int).SetString(q.AmountIn, 10); bigAmountIn.Cmp(big.NewInt(0)) < 1 {
		return errors.New("zero amount in")
	}

	return nil
}

type GetRouteResponse struct {
	Code    int                  `json:"code"`
	Message string               `json:"message"`
	Data    GetRouteResponseData `json:"data"`
}

type GetRouteResponseData struct {
	RouteSummary  RouteSummary `json:"routeSummary"`
	RouterAddress string       `json:"routerAddress"`
}

type BuildRouteRequest struct {
	RouteSummary      RouteSummary `json:"routeSummary"`
	DeadlineUnix      int64        `json:"deadline,omitempty"`
	SlippageTolerance int          `json:"slippageTolerance,omitempty"`
	Sender            string       `json:"sender,omitempty"`
	Recipient         string       `json:"recipient,omitempty"`
	Source            string       `json:"source,omitempty"`
	SkipSimulateTx    bool         `json:"skipSimulateTx,omitempty"`
}

type BuildRouteResponse struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    BuildRouteResponseData `json:"data"`
}

func (r *BuildRouteResponse) GetRouterAddress() common.Address {
	return common.HexToAddress(r.Data.RouterAddress)
}

type BuildRouteResponseData struct {
	AmountIn      string `json:"amountIn"`
	AmountInUsd   string `json:"amountInUsd"`
	AmountOut     string `json:"amountOut"`
	AmountOutUsd  string `json:"amountOutUsd"`
	Gas           string `json:"gas"`
	GasUsd        string `json:"gasUsd"`
	Data          string `json:"data"`
	RouterAddress string `json:"routerAddress"`
}

type RouteSummary struct {
	TokenIn      string    `json:"tokenIn"`
	AmountIn     string    `json:"amountIn"`
	AmountInUsd  string    `json:"amountInUsd"`
	TokenOut     string    `json:"tokenOut"`
	AmountOut    string    `json:"amountOut"`
	AmountOutUsd float64   `json:"amountOutUsd,string"`
	Gas          string    `json:"gas"`
	GasPrice     string    `json:"gasPrice"`
	GasUsd       string    `json:"gasUsd"`
	ExtraFee     ExtraFee  `json:"extraFee"`
	Route        [][]Route `json:"route"`
}

type ExtraFee struct {
	FeeAmount   string `json:"feeAmount"`
	ChargeFeeBy string `json:"chargeFeeBy"`
	IsInBps     bool   `json:"isInBps"`
	FeeReceiver string `json:"feeReceiver"`
}

type Route struct {
	Pool              string `json:"pool"`
	TokenIn           string `json:"tokenIn"`
	TokenOut          string `json:"tokenOut"`
	LimitReturnAmount string `json:"limitReturnAmount"`
	SwapAmount        string `json:"swapAmount"`
	AmountOut         string `json:"amountOut"`
	Exchange          string `json:"exchange"`
	PoolLength        int    `json:"poolLength"`
	PoolType          string `json:"poolType"`
	PoolExtra         any    `json:"poolExtra"`
	Extra             any    `json:"extra"`
}

// There is much more data in the pool extra field :crying:
// type PoolExtra struct {
// 	Type             string `json:"type"`
// 	DodoV1SellHelper string `json:"dodoV1SellHelper"`
// 	BaseToken        string `json:"baseToken"`
// 	QuoteToken       string `json:"quoteToken"`
// }

type getAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
	TokenType   string `json:"token_type"`
}
