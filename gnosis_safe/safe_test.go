package gnosis_safe

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/Hermes8905/evm-go/multisend"
)

func TestNewSafe(t *testing.T) {
	safeAddr := common.HexToAddress("0x0000000000000000000000000000000000001234")
	s, err := NewSafe(safeAddr, 137)
	if err != nil {
		t.Fatalf("NewSafe(137) error: %v", err)
	}
	if s.address != safeAddr {
		t.Errorf("address = %s, want %s", s.address.Hex(), safeAddr.Hex())
	}
	if s.chainID.Cmp(big.NewInt(137)) != 0 {
		t.Errorf("chainID = %s, want 137", s.chainID.String())
	}

	if _, err := NewSafe(safeAddr, 999); err == nil {
		t.Fatal("NewSafe(999) = nil error, want unsupported chain error")
	}
}

func TestSafeCreateTransaction(t *testing.T) {
	safeAddr := common.HexToAddress("0x0000000000000000000000000000000000001234")
	s, err := NewSafe(safeAddr, 137)
	if err != nil {
		t.Fatalf("NewSafe error: %v", err)
	}

	t.Run("empty_rejected", func(t *testing.T) {
		if _, err := s.CreateTransaction(nil, big.NewInt(0)); err == nil {
			t.Fatal("CreateTransaction(nil) = nil error, want error")
		}
	})

	t.Run("single_transaction_call", func(t *testing.T) {
		nonce := big.NewInt(7)
		tx, err := s.CreateTransaction([]Transaction{
			{
				To:    "0x1111111111111111111111111111111111111111",
				Value: "0x64",
				Data:  "0xdeadbeef",
			},
		}, nonce)
		if err != nil {
			t.Fatalf("CreateTransaction error: %v", err)
		}
		if tx.Data.Operation != Call {
			t.Errorf("Operation = %d, want Call (%d)", tx.Data.Operation, Call)
		}
		if tx.Data.To != common.HexToAddress("0x1111111111111111111111111111111111111111") {
			t.Errorf("To = %s", tx.Data.To.Hex())
		}
		if tx.Data.Value.Cmp(big.NewInt(100)) != 0 {
			t.Errorf("Value = %s, want 100", tx.Data.Value.String())
		}
		if !bytes.Equal(tx.Data.Data, common.FromHex("0xdeadbeef")) {
			t.Errorf("Data = %x, want deadbeef", tx.Data.Data)
		}
		if tx.Nonce.Cmp(nonce) != 0 {
			t.Errorf("Nonce = %s, want 7", tx.Nonce.String())
		}
		if tx.SafeTxGas.Sign() != 0 || tx.BaseGas.Sign() != 0 || tx.GasPrice.Sign() != 0 {
			t.Errorf("gas fields must default to zero")
		}
		if tx.GasToken != (common.Address{}) || tx.RefundReceiver != (common.Address{}) {
			t.Errorf("gas token and refund receiver must default to zero address")
		}
	})

	t.Run("multiple_transactions_delegatecall_multisend", func(t *testing.T) {
		rawTxs := []Transaction{
			{To: "0x1111111111111111111111111111111111111111", Value: "0", Data: "0xaa"},
			{To: "0x2222222222222222222222222222222222222222", Value: "500", Data: "0xbbcc"},
		}
		nonce := big.NewInt(12)
		safeTx, err := s.CreateTransaction(rawTxs, nonce)
		if err != nil {
			t.Fatalf("CreateTransaction error: %v", err)
		}
		if safeTx.Data.Operation != DelegateCall {
			t.Errorf("Operation = %d, want DelegateCall (%d)", safeTx.Data.Operation, DelegateCall)
		}
		if safeTx.Data.To != multisend.Address() {
			t.Errorf("To = %s, want multisend %s", safeTx.Data.To.Hex(), multisend.Address().Hex())
		}
		if safeTx.Data.Value.Sign() != 0 {
			t.Errorf("Value = %s, want 0", safeTx.Data.Value.String())
		}
		wantData, err := multisend.Encode([]multisend.Transaction{
			{Operation: 0, To: rawTxs[0].To, Value: rawTxs[0].Value, Data: rawTxs[0].Data},
			{Operation: 0, To: rawTxs[1].To, Value: rawTxs[1].Value, Data: rawTxs[1].Data},
		})
		if err != nil {
			t.Fatalf("multisend.Encode: %v", err)
		}
		if !bytes.Equal(safeTx.Data.Data, wantData) {
			t.Errorf("multisend calldata mismatch")
		}
		if safeTx.Nonce.Cmp(nonce) != 0 {
			t.Errorf("Nonce = %s, want 12", safeTx.Nonce.String())
		}
	})
}

func TestSafeSignTransaction(t *testing.T) {
	safeAddr := common.HexToAddress("0x0000000000000000000000000000000000001234")
	s, err := NewSafe(safeAddr, 137)
	if err != nil {
		t.Fatalf("NewSafe: %v", err)
	}
	tx, err := s.CreateTransaction([]Transaction{
		{To: "0xDDeeAa11220000000000000000000000000000aA", Value: "0", Data: "0xdeadbeef"},
	}, big.NewInt(0))
	if err != nil {
		t.Fatalf("CreateTransaction: %v", err)
	}

	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	signer := NewPrivateKeySigner(key, big.NewInt(137))

	sig, err := s.SignTransaction(tx, signer)
	if err != nil {
		t.Fatalf("SignTransaction: %v", err)
	}
	directSig, err := signer.Sign(safeAddr, tx)
	if err != nil {
		t.Fatalf("signer.Sign: %v", err)
	}
	if !bytes.Equal(sig, directSig) {
		t.Errorf("SignTransaction signature differs from signer.Sign")
	}
}

func TestSafeParseValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", "0"},
		{"0", "0"},
		{"0x0", "0"},
		{"0x00", "0"},
		{"0x10", "16"},
		{"0X20", "32"},
		{"999", "999"},
		{"invalid", "0"},
	}
	for _, tc := range cases {
		if got := parseValue(tc.in).String(); got != tc.want {
			t.Errorf("parseValue(%q) = %s, want %s", tc.in, got, tc.want)
		}
	}
}
