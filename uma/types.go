package uma

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type requestSettings struct {
	EventBased              bool     `abi:"eventBased"`
	RefundOnDispute         bool     `abi:"refundOnDispute"`
	CallbackOnPriceProposed bool     `abi:"callbackOnPriceProposed"`
	CallbackOnPriceDisputed bool     `abi:"callbackOnPriceDisputed"`
	CallbackOnPriceSettled  bool     `abi:"callbackOnPriceSettled"`
	Bond                    *big.Int `abi:"bond"`
	CustomLiveness          *big.Int `abi:"customLiveness"`
}

type OptimisticRequest struct {
	Proposer        common.Address  `abi:"proposer"`
	RequestSettings requestSettings `abi:"requestSettings"`
	ExpirationTime  *big.Int        `abi:"expirationTime"`
	FinalFee        *big.Int        `abi:"finalFee"`
}

type ProposePriceRequest struct {
	Oracle        common.Address
	Requester     common.Address
	Identifier    [32]byte
	Timestamp     *big.Int
	AncillaryData []byte
	Price         *big.Int
	Currency      common.Address
}

type RequestParams struct {
	Oracle        common.Address
	Requester     common.Address
	Identifier    [32]byte
	Timestamp     *big.Int
	AncillaryData []byte
}

type ProposalAction string

const (
	ActionSubmitted ProposalAction = "submitted"
	ActionPending   ProposalAction = "pending"
)

type PriceRequestEvent struct {
	Requester     common.Address
	Identifier    [32]byte
	Timestamp     *big.Int
	AncillaryData []byte
	Currency      common.Address
	Reward        *big.Int
	FinalFee      *big.Int
	BlockNumber   uint64
	TxHash        common.Hash
}
