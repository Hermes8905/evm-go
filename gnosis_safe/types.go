package gnosis_safe

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// Operation type for Safe transactions.
type Operation uint8

const (
	Call         Operation = 0
	DelegateCall Operation = 1
)

// Transaction is a raw contract call—analogous to safe-core-sdk's MetaTransaction.
type Transaction struct {
	To    string
	Data  string
	Value string
}

// TransactionData holds the core execution parameters of a Safe transaction,
// matching the TS SDK's SafeTransactionData struct.
type TransactionData struct {
	To        common.Address
	Value     *big.Int
	Data      []byte
	Operation Operation
}

// SafeTransaction matches the TS SDK's SafeTransaction interface.
type SafeTransaction struct {
	Data           TransactionData
	SafeTxGas      *big.Int
	BaseGas        *big.Int
	GasPrice       *big.Int
	GasToken       common.Address
	RefundReceiver common.Address
	Nonce          *big.Int
}
