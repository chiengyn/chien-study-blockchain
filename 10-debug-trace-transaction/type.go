package main

import (
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

type BlockOverrides struct {
	Number        *hexutil.Big    `json:"number,omitempty"`
	Difficulty    *hexutil.Big    `json:"difficulty,omitempty"` // No-op if we're simulating post-merge calls.
	Time          *hexutil.Uint64 `json:"time,omitempty"`
	GasLimit      *hexutil.Uint64 `json:"gasLimit,omitempty"`
	FeeRecipient  *common.Address `json:"feeRecipient,omitempty"`
	BaseFeePerGas *hexutil.Big    `json:"baseFeePerGas,omitempty"`
}

type CallLog struct {
	Address common.Address `json:"address"`
	Topics  []common.Hash  `json:"topics"`
	Data    hexutil.Bytes  `json:"data"`
	TxHash  common.Hash    `json:"transactionHash"`
}

type CallFrame struct {
	From         common.Address  `json:"from"`
	Gas          uint64          `json:"gas"`
	GasUsed      uint64          `json:"gasUsed"`
	To           *common.Address `json:"to,omitempty"`
	Input        []byte          `json:"input"`
	Output       []byte          `json:"output,omitempty"`
	Error        string          `json:"error,omitempty"`
	RevertReason string          `json:"revertReason,omitempty"`
	Calls        []CallFrame     `json:"calls,omitempty"`
	Logs         []CallLog       `json:"logs,omitempty"`
	Value        *big.Int        `json:"value,omitempty"`
}

// MarshalJSON marshals as JSON.
func (c CallFrame) MarshalJSON() ([]byte, error) {
	type CallFrame0 struct {
		From         common.Address  `json:"from"`
		Gas          hexutil.Uint64  `json:"gas"`
		GasUsed      hexutil.Uint64  `json:"gasUsed"`
		To           *common.Address `json:"to,omitempty"`
		Input        hexutil.Bytes   `json:"input"`
		Output       hexutil.Bytes   `json:"output,omitempty"`
		Error        string          `json:"error,omitempty"`
		RevertReason string          `json:"revertReason,omitempty"`
		Calls        []CallFrame     `json:"calls,omitempty"`
		Logs         []CallLog       `json:"logs,omitempty"`
		Value        *hexutil.Big    `json:"value,omitempty"`
		TypeString   string          `json:"type"`
	}
	var enc CallFrame0
	enc.From = c.From
	enc.Gas = hexutil.Uint64(c.Gas)
	enc.GasUsed = hexutil.Uint64(c.GasUsed)
	enc.To = c.To
	enc.Input = c.Input
	enc.Output = c.Output
	enc.Error = c.Error
	enc.RevertReason = c.RevertReason
	enc.Calls = c.Calls
	enc.Logs = c.Logs
	enc.Value = (*hexutil.Big)(c.Value)
	return json.Marshal(&enc)
}

// UnmarshalJSON unmarshals from JSON.
func (c *CallFrame) UnmarshalJSON(input []byte) error {
	type CallFrame0 struct {
		From         *common.Address `json:"from"`
		Gas          *hexutil.Uint64 `json:"gas"`
		GasUsed      *hexutil.Uint64 `json:"gasUsed"`
		To           *common.Address `json:"to,omitempty"`
		Input        *hexutil.Bytes  `json:"input"`
		Output       *hexutil.Bytes  `json:"output,omitempty"`
		Error        *string         `json:"error,omitempty"`
		RevertReason *string         `json:"revertReason,omitempty"`
		Calls        []CallFrame     `json:"calls,omitempty"`
		Logs         []CallLog       `json:"logs,omitempty"`
		Value        *hexutil.Big    `json:"value,omitempty"`
	}
	var dec CallFrame0
	if err := json.Unmarshal(input, &dec); err != nil {
		return err
	}
	if dec.From != nil {
		c.From = *dec.From
	}
	if dec.Gas != nil {
		c.Gas = uint64(*dec.Gas)
	}
	if dec.GasUsed != nil {
		c.GasUsed = uint64(*dec.GasUsed)
	}
	if dec.To != nil {
		c.To = dec.To
	}
	if dec.Input != nil {
		c.Input = *dec.Input
	}
	if dec.Output != nil {
		c.Output = *dec.Output
	}
	if dec.Error != nil {
		c.Error = *dec.Error
	}
	if dec.RevertReason != nil {
		c.RevertReason = *dec.RevertReason
	}
	if dec.Calls != nil {
		c.Calls = dec.Calls
	}

	if dec.Value != nil {
		c.Value = (*big.Int)(dec.Value)
	}
	if dec.Logs != nil {
		c.Logs = dec.Logs
	}
	return nil
}

type CallFrameError struct {
	Err          string
	RevertReason string
	ErrCode      string
}

func (e CallFrameError) Error() string {
	return fmt.Sprintf("error: %s, revert reason: %s, error code: %s", e.Err, e.RevertReason, e.ErrCode)
}

func (e CallFrameError) IsErrorCodeContract() bool {
	return e.ErrCode != ""
}
