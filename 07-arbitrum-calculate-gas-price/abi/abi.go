// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package abi

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// AbiMetaData contains all meta data concerning the Abi contract.
var AbiMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"getAmortizedCostCapBips\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCurrentTxL1GasFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getGasAccountingParams\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getGasBacklog\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getGasBacklogTolerance\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1BaseFeeEstimate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1BaseFeeEstimateInertia\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1FeesAvailable\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1GasPriceEstimate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1PricingEquilibrationUnits\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1PricingFundsDueForRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1PricingSurplus\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1PricingUnitsSinceUpdate\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1RewardRate\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL1RewardRecipient\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastL1PricingSurplus\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastL1PricingUpdateTime\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinimumGasPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPerBatchGasCharge\",\"outputs\":[{\"internalType\":\"int64\",\"name\":\"\",\"type\":\"int64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPricesInArbGas\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"aggregator\",\"type\":\"address\"}],\"name\":\"getPricesInArbGasWithAggregator\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPricesInWei\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"aggregator\",\"type\":\"address\"}],\"name\":\"getPricesInWeiWithAggregator\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPricingInertia\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// AbiABI is the input ABI used to generate the binding from.
// Deprecated: Use AbiMetaData.ABI instead.
var AbiABI = AbiMetaData.ABI

// Abi is an auto generated Go binding around an Ethereum contract.
type Abi struct {
	AbiCaller     // Read-only binding to the contract
	AbiTransactor // Write-only binding to the contract
	AbiFilterer   // Log filterer for contract events
}

// AbiCaller is an auto generated read-only Go binding around an Ethereum contract.
type AbiCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbiTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AbiTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbiFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AbiFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbiSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AbiSession struct {
	Contract     *Abi              // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AbiCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AbiCallerSession struct {
	Contract *AbiCaller    // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// AbiTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AbiTransactorSession struct {
	Contract     *AbiTransactor    // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AbiRaw is an auto generated low-level Go binding around an Ethereum contract.
type AbiRaw struct {
	Contract *Abi // Generic contract binding to access the raw methods on
}

// AbiCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AbiCallerRaw struct {
	Contract *AbiCaller // Generic read-only contract binding to access the raw methods on
}

// AbiTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AbiTransactorRaw struct {
	Contract *AbiTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAbi creates a new instance of Abi, bound to a specific deployed contract.
func NewAbi(address common.Address, backend bind.ContractBackend) (*Abi, error) {
	contract, err := bindAbi(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Abi{AbiCaller: AbiCaller{contract: contract}, AbiTransactor: AbiTransactor{contract: contract}, AbiFilterer: AbiFilterer{contract: contract}}, nil
}

// NewAbiCaller creates a new read-only instance of Abi, bound to a specific deployed contract.
func NewAbiCaller(address common.Address, caller bind.ContractCaller) (*AbiCaller, error) {
	contract, err := bindAbi(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AbiCaller{contract: contract}, nil
}

// NewAbiTransactor creates a new write-only instance of Abi, bound to a specific deployed contract.
func NewAbiTransactor(address common.Address, transactor bind.ContractTransactor) (*AbiTransactor, error) {
	contract, err := bindAbi(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AbiTransactor{contract: contract}, nil
}

// NewAbiFilterer creates a new log filterer instance of Abi, bound to a specific deployed contract.
func NewAbiFilterer(address common.Address, filterer bind.ContractFilterer) (*AbiFilterer, error) {
	contract, err := bindAbi(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AbiFilterer{contract: contract}, nil
}

// bindAbi binds a generic wrapper to an already deployed contract.
func bindAbi(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AbiMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Abi *AbiRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Abi.Contract.AbiCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Abi *AbiRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Abi.Contract.AbiTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Abi *AbiRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Abi.Contract.AbiTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Abi *AbiCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Abi.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Abi *AbiTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Abi.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Abi *AbiTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Abi.Contract.contract.Transact(opts, method, params...)
}

// GetAmortizedCostCapBips is a free data retrieval call binding the contract method 0x7a7d6beb.
//
// Solidity: function getAmortizedCostCapBips() view returns(uint64)
func (_Abi *AbiCaller) GetAmortizedCostCapBips(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getAmortizedCostCapBips")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetAmortizedCostCapBips is a free data retrieval call binding the contract method 0x7a7d6beb.
//
// Solidity: function getAmortizedCostCapBips() view returns(uint64)
func (_Abi *AbiSession) GetAmortizedCostCapBips() (uint64, error) {
	return _Abi.Contract.GetAmortizedCostCapBips(&_Abi.CallOpts)
}

// GetAmortizedCostCapBips is a free data retrieval call binding the contract method 0x7a7d6beb.
//
// Solidity: function getAmortizedCostCapBips() view returns(uint64)
func (_Abi *AbiCallerSession) GetAmortizedCostCapBips() (uint64, error) {
	return _Abi.Contract.GetAmortizedCostCapBips(&_Abi.CallOpts)
}

// GetCurrentTxL1GasFees is a free data retrieval call binding the contract method 0xc6f7de0e.
//
// Solidity: function getCurrentTxL1GasFees() view returns(uint256)
func (_Abi *AbiCaller) GetCurrentTxL1GasFees(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getCurrentTxL1GasFees")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCurrentTxL1GasFees is a free data retrieval call binding the contract method 0xc6f7de0e.
//
// Solidity: function getCurrentTxL1GasFees() view returns(uint256)
func (_Abi *AbiSession) GetCurrentTxL1GasFees() (*big.Int, error) {
	return _Abi.Contract.GetCurrentTxL1GasFees(&_Abi.CallOpts)
}

// GetCurrentTxL1GasFees is a free data retrieval call binding the contract method 0xc6f7de0e.
//
// Solidity: function getCurrentTxL1GasFees() view returns(uint256)
func (_Abi *AbiCallerSession) GetCurrentTxL1GasFees() (*big.Int, error) {
	return _Abi.Contract.GetCurrentTxL1GasFees(&_Abi.CallOpts)
}

// GetGasAccountingParams is a free data retrieval call binding the contract method 0x612af178.
//
// Solidity: function getGasAccountingParams() view returns(uint256, uint256, uint256)
func (_Abi *AbiCaller) GetGasAccountingParams(opts *bind.CallOpts) (*big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getGasAccountingParams")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return out0, out1, out2, err

}

// GetGasAccountingParams is a free data retrieval call binding the contract method 0x612af178.
//
// Solidity: function getGasAccountingParams() view returns(uint256, uint256, uint256)
func (_Abi *AbiSession) GetGasAccountingParams() (*big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetGasAccountingParams(&_Abi.CallOpts)
}

// GetGasAccountingParams is a free data retrieval call binding the contract method 0x612af178.
//
// Solidity: function getGasAccountingParams() view returns(uint256, uint256, uint256)
func (_Abi *AbiCallerSession) GetGasAccountingParams() (*big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetGasAccountingParams(&_Abi.CallOpts)
}

// GetGasBacklog is a free data retrieval call binding the contract method 0x1d5b5c20.
//
// Solidity: function getGasBacklog() view returns(uint64)
func (_Abi *AbiCaller) GetGasBacklog(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getGasBacklog")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetGasBacklog is a free data retrieval call binding the contract method 0x1d5b5c20.
//
// Solidity: function getGasBacklog() view returns(uint64)
func (_Abi *AbiSession) GetGasBacklog() (uint64, error) {
	return _Abi.Contract.GetGasBacklog(&_Abi.CallOpts)
}

// GetGasBacklog is a free data retrieval call binding the contract method 0x1d5b5c20.
//
// Solidity: function getGasBacklog() view returns(uint64)
func (_Abi *AbiCallerSession) GetGasBacklog() (uint64, error) {
	return _Abi.Contract.GetGasBacklog(&_Abi.CallOpts)
}

// GetGasBacklogTolerance is a free data retrieval call binding the contract method 0x25754f91.
//
// Solidity: function getGasBacklogTolerance() view returns(uint64)
func (_Abi *AbiCaller) GetGasBacklogTolerance(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getGasBacklogTolerance")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetGasBacklogTolerance is a free data retrieval call binding the contract method 0x25754f91.
//
// Solidity: function getGasBacklogTolerance() view returns(uint64)
func (_Abi *AbiSession) GetGasBacklogTolerance() (uint64, error) {
	return _Abi.Contract.GetGasBacklogTolerance(&_Abi.CallOpts)
}

// GetGasBacklogTolerance is a free data retrieval call binding the contract method 0x25754f91.
//
// Solidity: function getGasBacklogTolerance() view returns(uint64)
func (_Abi *AbiCallerSession) GetGasBacklogTolerance() (uint64, error) {
	return _Abi.Contract.GetGasBacklogTolerance(&_Abi.CallOpts)
}

// GetL1BaseFeeEstimate is a free data retrieval call binding the contract method 0xf5d6ded7.
//
// Solidity: function getL1BaseFeeEstimate() view returns(uint256)
func (_Abi *AbiCaller) GetL1BaseFeeEstimate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1BaseFeeEstimate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetL1BaseFeeEstimate is a free data retrieval call binding the contract method 0xf5d6ded7.
//
// Solidity: function getL1BaseFeeEstimate() view returns(uint256)
func (_Abi *AbiSession) GetL1BaseFeeEstimate() (*big.Int, error) {
	return _Abi.Contract.GetL1BaseFeeEstimate(&_Abi.CallOpts)
}

// GetL1BaseFeeEstimate is a free data retrieval call binding the contract method 0xf5d6ded7.
//
// Solidity: function getL1BaseFeeEstimate() view returns(uint256)
func (_Abi *AbiCallerSession) GetL1BaseFeeEstimate() (*big.Int, error) {
	return _Abi.Contract.GetL1BaseFeeEstimate(&_Abi.CallOpts)
}

// GetL1BaseFeeEstimateInertia is a free data retrieval call binding the contract method 0x29eb31ee.
//
// Solidity: function getL1BaseFeeEstimateInertia() view returns(uint64)
func (_Abi *AbiCaller) GetL1BaseFeeEstimateInertia(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1BaseFeeEstimateInertia")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetL1BaseFeeEstimateInertia is a free data retrieval call binding the contract method 0x29eb31ee.
//
// Solidity: function getL1BaseFeeEstimateInertia() view returns(uint64)
func (_Abi *AbiSession) GetL1BaseFeeEstimateInertia() (uint64, error) {
	return _Abi.Contract.GetL1BaseFeeEstimateInertia(&_Abi.CallOpts)
}

// GetL1BaseFeeEstimateInertia is a free data retrieval call binding the contract method 0x29eb31ee.
//
// Solidity: function getL1BaseFeeEstimateInertia() view returns(uint64)
func (_Abi *AbiCallerSession) GetL1BaseFeeEstimateInertia() (uint64, error) {
	return _Abi.Contract.GetL1BaseFeeEstimateInertia(&_Abi.CallOpts)
}

// GetL1FeesAvailable is a free data retrieval call binding the contract method 0x5b39d23c.
//
// Solidity: function getL1FeesAvailable() view returns(uint256)
func (_Abi *AbiCaller) GetL1FeesAvailable(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1FeesAvailable")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetL1FeesAvailable is a free data retrieval call binding the contract method 0x5b39d23c.
//
// Solidity: function getL1FeesAvailable() view returns(uint256)
func (_Abi *AbiSession) GetL1FeesAvailable() (*big.Int, error) {
	return _Abi.Contract.GetL1FeesAvailable(&_Abi.CallOpts)
}

// GetL1FeesAvailable is a free data retrieval call binding the contract method 0x5b39d23c.
//
// Solidity: function getL1FeesAvailable() view returns(uint256)
func (_Abi *AbiCallerSession) GetL1FeesAvailable() (*big.Int, error) {
	return _Abi.Contract.GetL1FeesAvailable(&_Abi.CallOpts)
}

// GetL1GasPriceEstimate is a free data retrieval call binding the contract method 0x055f362f.
//
// Solidity: function getL1GasPriceEstimate() view returns(uint256)
func (_Abi *AbiCaller) GetL1GasPriceEstimate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1GasPriceEstimate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetL1GasPriceEstimate is a free data retrieval call binding the contract method 0x055f362f.
//
// Solidity: function getL1GasPriceEstimate() view returns(uint256)
func (_Abi *AbiSession) GetL1GasPriceEstimate() (*big.Int, error) {
	return _Abi.Contract.GetL1GasPriceEstimate(&_Abi.CallOpts)
}

// GetL1GasPriceEstimate is a free data retrieval call binding the contract method 0x055f362f.
//
// Solidity: function getL1GasPriceEstimate() view returns(uint256)
func (_Abi *AbiCallerSession) GetL1GasPriceEstimate() (*big.Int, error) {
	return _Abi.Contract.GetL1GasPriceEstimate(&_Abi.CallOpts)
}

// GetL1PricingEquilibrationUnits is a free data retrieval call binding the contract method 0xad26ce90.
//
// Solidity: function getL1PricingEquilibrationUnits() view returns(uint256)
func (_Abi *AbiCaller) GetL1PricingEquilibrationUnits(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1PricingEquilibrationUnits")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetL1PricingEquilibrationUnits is a free data retrieval call binding the contract method 0xad26ce90.
//
// Solidity: function getL1PricingEquilibrationUnits() view returns(uint256)
func (_Abi *AbiSession) GetL1PricingEquilibrationUnits() (*big.Int, error) {
	return _Abi.Contract.GetL1PricingEquilibrationUnits(&_Abi.CallOpts)
}

// GetL1PricingEquilibrationUnits is a free data retrieval call binding the contract method 0xad26ce90.
//
// Solidity: function getL1PricingEquilibrationUnits() view returns(uint256)
func (_Abi *AbiCallerSession) GetL1PricingEquilibrationUnits() (*big.Int, error) {
	return _Abi.Contract.GetL1PricingEquilibrationUnits(&_Abi.CallOpts)
}

// GetL1PricingFundsDueForRewards is a free data retrieval call binding the contract method 0x963d6002.
//
// Solidity: function getL1PricingFundsDueForRewards() view returns(uint256)
func (_Abi *AbiCaller) GetL1PricingFundsDueForRewards(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1PricingFundsDueForRewards")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetL1PricingFundsDueForRewards is a free data retrieval call binding the contract method 0x963d6002.
//
// Solidity: function getL1PricingFundsDueForRewards() view returns(uint256)
func (_Abi *AbiSession) GetL1PricingFundsDueForRewards() (*big.Int, error) {
	return _Abi.Contract.GetL1PricingFundsDueForRewards(&_Abi.CallOpts)
}

// GetL1PricingFundsDueForRewards is a free data retrieval call binding the contract method 0x963d6002.
//
// Solidity: function getL1PricingFundsDueForRewards() view returns(uint256)
func (_Abi *AbiCallerSession) GetL1PricingFundsDueForRewards() (*big.Int, error) {
	return _Abi.Contract.GetL1PricingFundsDueForRewards(&_Abi.CallOpts)
}

// GetL1PricingSurplus is a free data retrieval call binding the contract method 0x520acdd7.
//
// Solidity: function getL1PricingSurplus() view returns(int256)
func (_Abi *AbiCaller) GetL1PricingSurplus(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1PricingSurplus")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetL1PricingSurplus is a free data retrieval call binding the contract method 0x520acdd7.
//
// Solidity: function getL1PricingSurplus() view returns(int256)
func (_Abi *AbiSession) GetL1PricingSurplus() (*big.Int, error) {
	return _Abi.Contract.GetL1PricingSurplus(&_Abi.CallOpts)
}

// GetL1PricingSurplus is a free data retrieval call binding the contract method 0x520acdd7.
//
// Solidity: function getL1PricingSurplus() view returns(int256)
func (_Abi *AbiCallerSession) GetL1PricingSurplus() (*big.Int, error) {
	return _Abi.Contract.GetL1PricingSurplus(&_Abi.CallOpts)
}

// GetL1PricingUnitsSinceUpdate is a free data retrieval call binding the contract method 0xeff01306.
//
// Solidity: function getL1PricingUnitsSinceUpdate() view returns(uint64)
func (_Abi *AbiCaller) GetL1PricingUnitsSinceUpdate(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1PricingUnitsSinceUpdate")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetL1PricingUnitsSinceUpdate is a free data retrieval call binding the contract method 0xeff01306.
//
// Solidity: function getL1PricingUnitsSinceUpdate() view returns(uint64)
func (_Abi *AbiSession) GetL1PricingUnitsSinceUpdate() (uint64, error) {
	return _Abi.Contract.GetL1PricingUnitsSinceUpdate(&_Abi.CallOpts)
}

// GetL1PricingUnitsSinceUpdate is a free data retrieval call binding the contract method 0xeff01306.
//
// Solidity: function getL1PricingUnitsSinceUpdate() view returns(uint64)
func (_Abi *AbiCallerSession) GetL1PricingUnitsSinceUpdate() (uint64, error) {
	return _Abi.Contract.GetL1PricingUnitsSinceUpdate(&_Abi.CallOpts)
}

// GetL1RewardRate is a free data retrieval call binding the contract method 0x8a5b1d28.
//
// Solidity: function getL1RewardRate() view returns(uint64)
func (_Abi *AbiCaller) GetL1RewardRate(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1RewardRate")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetL1RewardRate is a free data retrieval call binding the contract method 0x8a5b1d28.
//
// Solidity: function getL1RewardRate() view returns(uint64)
func (_Abi *AbiSession) GetL1RewardRate() (uint64, error) {
	return _Abi.Contract.GetL1RewardRate(&_Abi.CallOpts)
}

// GetL1RewardRate is a free data retrieval call binding the contract method 0x8a5b1d28.
//
// Solidity: function getL1RewardRate() view returns(uint64)
func (_Abi *AbiCallerSession) GetL1RewardRate() (uint64, error) {
	return _Abi.Contract.GetL1RewardRate(&_Abi.CallOpts)
}

// GetL1RewardRecipient is a free data retrieval call binding the contract method 0x9e6d7e31.
//
// Solidity: function getL1RewardRecipient() view returns(address)
func (_Abi *AbiCaller) GetL1RewardRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getL1RewardRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetL1RewardRecipient is a free data retrieval call binding the contract method 0x9e6d7e31.
//
// Solidity: function getL1RewardRecipient() view returns(address)
func (_Abi *AbiSession) GetL1RewardRecipient() (common.Address, error) {
	return _Abi.Contract.GetL1RewardRecipient(&_Abi.CallOpts)
}

// GetL1RewardRecipient is a free data retrieval call binding the contract method 0x9e6d7e31.
//
// Solidity: function getL1RewardRecipient() view returns(address)
func (_Abi *AbiCallerSession) GetL1RewardRecipient() (common.Address, error) {
	return _Abi.Contract.GetL1RewardRecipient(&_Abi.CallOpts)
}

// GetLastL1PricingSurplus is a free data retrieval call binding the contract method 0x2987d027.
//
// Solidity: function getLastL1PricingSurplus() view returns(int256)
func (_Abi *AbiCaller) GetLastL1PricingSurplus(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getLastL1PricingSurplus")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLastL1PricingSurplus is a free data retrieval call binding the contract method 0x2987d027.
//
// Solidity: function getLastL1PricingSurplus() view returns(int256)
func (_Abi *AbiSession) GetLastL1PricingSurplus() (*big.Int, error) {
	return _Abi.Contract.GetLastL1PricingSurplus(&_Abi.CallOpts)
}

// GetLastL1PricingSurplus is a free data retrieval call binding the contract method 0x2987d027.
//
// Solidity: function getLastL1PricingSurplus() view returns(int256)
func (_Abi *AbiCallerSession) GetLastL1PricingSurplus() (*big.Int, error) {
	return _Abi.Contract.GetLastL1PricingSurplus(&_Abi.CallOpts)
}

// GetLastL1PricingUpdateTime is a free data retrieval call binding the contract method 0x138b47b4.
//
// Solidity: function getLastL1PricingUpdateTime() view returns(uint64)
func (_Abi *AbiCaller) GetLastL1PricingUpdateTime(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getLastL1PricingUpdateTime")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetLastL1PricingUpdateTime is a free data retrieval call binding the contract method 0x138b47b4.
//
// Solidity: function getLastL1PricingUpdateTime() view returns(uint64)
func (_Abi *AbiSession) GetLastL1PricingUpdateTime() (uint64, error) {
	return _Abi.Contract.GetLastL1PricingUpdateTime(&_Abi.CallOpts)
}

// GetLastL1PricingUpdateTime is a free data retrieval call binding the contract method 0x138b47b4.
//
// Solidity: function getLastL1PricingUpdateTime() view returns(uint64)
func (_Abi *AbiCallerSession) GetLastL1PricingUpdateTime() (uint64, error) {
	return _Abi.Contract.GetLastL1PricingUpdateTime(&_Abi.CallOpts)
}

// GetMinimumGasPrice is a free data retrieval call binding the contract method 0xf918379a.
//
// Solidity: function getMinimumGasPrice() view returns(uint256)
func (_Abi *AbiCaller) GetMinimumGasPrice(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getMinimumGasPrice")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMinimumGasPrice is a free data retrieval call binding the contract method 0xf918379a.
//
// Solidity: function getMinimumGasPrice() view returns(uint256)
func (_Abi *AbiSession) GetMinimumGasPrice() (*big.Int, error) {
	return _Abi.Contract.GetMinimumGasPrice(&_Abi.CallOpts)
}

// GetMinimumGasPrice is a free data retrieval call binding the contract method 0xf918379a.
//
// Solidity: function getMinimumGasPrice() view returns(uint256)
func (_Abi *AbiCallerSession) GetMinimumGasPrice() (*big.Int, error) {
	return _Abi.Contract.GetMinimumGasPrice(&_Abi.CallOpts)
}

// GetPerBatchGasCharge is a free data retrieval call binding the contract method 0x6ecca45a.
//
// Solidity: function getPerBatchGasCharge() view returns(int64)
func (_Abi *AbiCaller) GetPerBatchGasCharge(opts *bind.CallOpts) (int64, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getPerBatchGasCharge")

	if err != nil {
		return *new(int64), err
	}

	out0 := *abi.ConvertType(out[0], new(int64)).(*int64)

	return out0, err

}

// GetPerBatchGasCharge is a free data retrieval call binding the contract method 0x6ecca45a.
//
// Solidity: function getPerBatchGasCharge() view returns(int64)
func (_Abi *AbiSession) GetPerBatchGasCharge() (int64, error) {
	return _Abi.Contract.GetPerBatchGasCharge(&_Abi.CallOpts)
}

// GetPerBatchGasCharge is a free data retrieval call binding the contract method 0x6ecca45a.
//
// Solidity: function getPerBatchGasCharge() view returns(int64)
func (_Abi *AbiCallerSession) GetPerBatchGasCharge() (int64, error) {
	return _Abi.Contract.GetPerBatchGasCharge(&_Abi.CallOpts)
}

// GetPricesInArbGas is a free data retrieval call binding the contract method 0x02199f34.
//
// Solidity: function getPricesInArbGas() view returns(uint256, uint256, uint256)
func (_Abi *AbiCaller) GetPricesInArbGas(opts *bind.CallOpts) (*big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getPricesInArbGas")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return out0, out1, out2, err

}

// GetPricesInArbGas is a free data retrieval call binding the contract method 0x02199f34.
//
// Solidity: function getPricesInArbGas() view returns(uint256, uint256, uint256)
func (_Abi *AbiSession) GetPricesInArbGas() (*big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetPricesInArbGas(&_Abi.CallOpts)
}

// GetPricesInArbGas is a free data retrieval call binding the contract method 0x02199f34.
//
// Solidity: function getPricesInArbGas() view returns(uint256, uint256, uint256)
func (_Abi *AbiCallerSession) GetPricesInArbGas() (*big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetPricesInArbGas(&_Abi.CallOpts)
}

// GetPricesInArbGasWithAggregator is a free data retrieval call binding the contract method 0x7a1ea732.
//
// Solidity: function getPricesInArbGasWithAggregator(address aggregator) view returns(uint256, uint256, uint256)
func (_Abi *AbiCaller) GetPricesInArbGasWithAggregator(opts *bind.CallOpts, aggregator common.Address) (*big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getPricesInArbGasWithAggregator", aggregator)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return out0, out1, out2, err

}

// GetPricesInArbGasWithAggregator is a free data retrieval call binding the contract method 0x7a1ea732.
//
// Solidity: function getPricesInArbGasWithAggregator(address aggregator) view returns(uint256, uint256, uint256)
func (_Abi *AbiSession) GetPricesInArbGasWithAggregator(aggregator common.Address) (*big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetPricesInArbGasWithAggregator(&_Abi.CallOpts, aggregator)
}

// GetPricesInArbGasWithAggregator is a free data retrieval call binding the contract method 0x7a1ea732.
//
// Solidity: function getPricesInArbGasWithAggregator(address aggregator) view returns(uint256, uint256, uint256)
func (_Abi *AbiCallerSession) GetPricesInArbGasWithAggregator(aggregator common.Address) (*big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetPricesInArbGasWithAggregator(&_Abi.CallOpts, aggregator)
}

// GetPricesInWei is a free data retrieval call binding the contract method 0x41b247a8.
//
// Solidity: function getPricesInWei() view returns(uint256, uint256, uint256, uint256, uint256, uint256)
func (_Abi *AbiCaller) GetPricesInWei(opts *bind.CallOpts) (*big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getPricesInWei")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	out4 := *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	out5 := *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return out0, out1, out2, out3, out4, out5, err

}

// GetPricesInWei is a free data retrieval call binding the contract method 0x41b247a8.
//
// Solidity: function getPricesInWei() view returns(uint256, uint256, uint256, uint256, uint256, uint256)
func (_Abi *AbiSession) GetPricesInWei() (*big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetPricesInWei(&_Abi.CallOpts)
}

// GetPricesInWei is a free data retrieval call binding the contract method 0x41b247a8.
//
// Solidity: function getPricesInWei() view returns(uint256, uint256, uint256, uint256, uint256, uint256)
func (_Abi *AbiCallerSession) GetPricesInWei() (*big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetPricesInWei(&_Abi.CallOpts)
}

// GetPricesInWeiWithAggregator is a free data retrieval call binding the contract method 0xba9c916e.
//
// Solidity: function getPricesInWeiWithAggregator(address aggregator) view returns(uint256, uint256, uint256, uint256, uint256, uint256)
func (_Abi *AbiCaller) GetPricesInWeiWithAggregator(opts *bind.CallOpts, aggregator common.Address) (*big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getPricesInWeiWithAggregator", aggregator)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	out4 := *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	out5 := *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return out0, out1, out2, out3, out4, out5, err

}

// GetPricesInWeiWithAggregator is a free data retrieval call binding the contract method 0xba9c916e.
//
// Solidity: function getPricesInWeiWithAggregator(address aggregator) view returns(uint256, uint256, uint256, uint256, uint256, uint256)
func (_Abi *AbiSession) GetPricesInWeiWithAggregator(aggregator common.Address) (*big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetPricesInWeiWithAggregator(&_Abi.CallOpts, aggregator)
}

// GetPricesInWeiWithAggregator is a free data retrieval call binding the contract method 0xba9c916e.
//
// Solidity: function getPricesInWeiWithAggregator(address aggregator) view returns(uint256, uint256, uint256, uint256, uint256, uint256)
func (_Abi *AbiCallerSession) GetPricesInWeiWithAggregator(aggregator common.Address) (*big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _Abi.Contract.GetPricesInWeiWithAggregator(&_Abi.CallOpts, aggregator)
}

// GetPricingInertia is a free data retrieval call binding the contract method 0x3dfb45b9.
//
// Solidity: function getPricingInertia() view returns(uint64)
func (_Abi *AbiCaller) GetPricingInertia(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Abi.contract.Call(opts, &out, "getPricingInertia")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetPricingInertia is a free data retrieval call binding the contract method 0x3dfb45b9.
//
// Solidity: function getPricingInertia() view returns(uint64)
func (_Abi *AbiSession) GetPricingInertia() (uint64, error) {
	return _Abi.Contract.GetPricingInertia(&_Abi.CallOpts)
}

// GetPricingInertia is a free data retrieval call binding the contract method 0x3dfb45b9.
//
// Solidity: function getPricingInertia() view returns(uint64)
func (_Abi *AbiCallerSession) GetPricingInertia() (uint64, error) {
	return _Abi.Contract.GetPricingInertia(&_Abi.CallOpts)
}
