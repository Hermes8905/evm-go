package gnosis_safe

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"

	"github.com/Hermes8905/evm-go/multisend"
)

// Safe represents a Gnosis Safe wallet. Analagous to safe-core-sdk's Safe class.
// It holds the Safe address and chain config, and provides methods to create
// transactions, compute hashes, and coordinate signing.
type Safe struct {
	address common.Address
	config  Config
	chainID *big.Int
}

// NewSafe creates a Safe instance for an existing Safe wallet.
func NewSafe(address common.Address, chainID uint64) (*Safe, error) {
	cfg, err := GetConfigForChain(chainID)
	if err != nil {
		return nil, err
	}
	return &Safe{
		address: address,
		config:  cfg,
		chainID: new(big.Int).SetUint64(chainID),
	}, nil
}

// CreateTransaction builds a SafeTransaction from raw Transaction(s).
// For multiple transactions, they are batched into a single MultiSend call.
// The nonce must be provided (fetch via GetNonce from the relayer or RPC).
// Matches safe-core-sdk's safe.createTransaction({ transactions }).
func (s *Safe) CreateTransaction(txs []Transaction, nonce *big.Int) (*SafeTransaction, error) {
	if len(txs) == 0 {
		return nil, fmt.Errorf("no transactions to execute")
	}

	if len(txs) == 1 {
		tx := txs[0]
		return &SafeTransaction{
			Data: TransactionData{
				To:        common.HexToAddress(tx.To),
				Value:     parseValue(tx.Value),
				Data:      common.FromHex(tx.Data),
				Operation: Call,
			},
			SafeTxGas:      big.NewInt(0),
			BaseGas:        big.NewInt(0),
			GasPrice:       big.NewInt(0),
			GasToken:       common.Address{},
			RefundReceiver: common.Address{},
			Nonce:          nonce,
		}, nil
	}

	msTxs := make([]multisend.Transaction, len(txs))
	for i, tx := range txs {
		msTxs[i] = multisend.Transaction{
			Operation: 0,
			To:        tx.To,
			Value:     tx.Value,
			Data:      tx.Data,
		}
	}
	calldata, err := multisend.Encode(msTxs)
	if err != nil {
		return nil, fmt.Errorf("encode multisend: %w", err)
	}

	return &SafeTransaction{
		Data: TransactionData{
			To:        multisend.Address(),
			Value:     big.NewInt(0),
			Data:      calldata,
			Operation: DelegateCall,
		},
		SafeTxGas:      big.NewInt(0),
		BaseGas:        big.NewInt(0),
		GasPrice:       big.NewInt(0),
		GasToken:       common.Address{},
		RefundReceiver: common.Address{},
		Nonce:          nonce,
	}, nil
}

func parseValue(s string) *big.Int {
	s = strings.TrimSpace(s)
	if s == "" || s == "0" || s == "0x0" || s == "0x00" {
		return big.NewInt(0)
	}
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		v, _ := new(big.Int).SetString(s[2:], 16)
		if v != nil {
			return v
		}
	}
	v, _ := new(big.Int).SetString(s, 10)
	if v != nil {
		return v
	}
	return big.NewInt(0)
}

// SignTransaction signs a Safe transaction using the provided signer.
func (s *Safe) SignTransaction(tx *SafeTransaction, signer Signer) ([]byte, error) {
	return signer.Sign(s.address, tx)
}
