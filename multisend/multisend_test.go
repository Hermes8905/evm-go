package multisend

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

func TestEncodeEmpty(t *testing.T) {
	if _, err := Encode(nil); err == nil {
		t.Fatal("Encode(nil) = nil error, want error")
	}
	if _, err := Encode([]Transaction{}); err == nil {
		t.Fatal("Encode([]) = nil error, want error")
	}
}

func TestEncodeMultipleTransactions(t *testing.T) {
	txs := []Transaction{
		{
			Operation: 0,
			To:        "0x1111111111111111111111111111111111111111",
			Value:     "0",
			Data:      "0xdeadbeef",
		},
		{
			Operation: 1,
			To:        "0x2222222222222222222222222222222222222222",
			Value:     "1000000000000000000",
			Data:      "0x",
		},
		{
			Operation: 0,
			To:        "0x3333333333333333333333333333333333333333",
			Value:     "0x1a",
			Data:      "0x0102030405",
		},
	}

	calldata, err := Encode(txs)
	if err != nil {
		t.Fatalf("Encode error: %v", err)
	}

	// keccak256("multiSend(bytes)")[:4] = 0x8d80ff0a
	wantSelector, _ := hex.DecodeString("8d80ff0a")
	if len(calldata) < 4 || !bytes.Equal(calldata[:4], wantSelector) {
		t.Fatalf("selector = %x, want %x", calldata[:4], wantSelector)
	}

	parsedABI, err := abi.JSON(strings.NewReader(multiSendABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	unpacked, err := parsedABI.Methods["multiSend"].Inputs.Unpack(calldata[4:])
	if err != nil {
		t.Fatalf("unpack multiSend inputs: %v", err)
	}
	packedBytes, ok := unpacked[0].([]byte)
	if !ok {
		t.Fatalf("unpacked type = %T, want []byte", unpacked[0])
	}

	wantValues := []*big.Int{
		big.NewInt(0),
		new(big.Int).SetUint64(1_000_000_000_000_000_000),
		big.NewInt(0x1a),
	}

	offset := 0
	for i, tx := range txs {
		if offset+85 > len(packedBytes) {
			t.Fatalf("tx[%d]: truncated packed header at offset %d (len=%d)", i, offset, len(packedBytes))
		}
		gotOp := packedBytes[offset]
		offset++
		gotTo := common.BytesToAddress(packedBytes[offset : offset+20])
		offset += 20
		gotVal := new(big.Int).SetBytes(packedBytes[offset : offset+32])
		offset += 32
		gotLen := new(big.Int).SetBytes(packedBytes[offset : offset+32]).Int64()
		offset += 32
		if offset+int(gotLen) > len(packedBytes) {
			t.Fatalf("tx[%d]: truncated data len=%d at offset %d", i, gotLen, offset)
		}
		gotData := packedBytes[offset : offset+int(gotLen)]
		offset += int(gotLen)

		if gotOp != tx.Operation {
			t.Errorf("tx[%d] op = %d, want %d", i, gotOp, tx.Operation)
		}
		if gotTo != common.HexToAddress(tx.To) {
			t.Errorf("tx[%d] to = %s, want %s", i, gotTo.Hex(), common.HexToAddress(tx.To).Hex())
		}
		if gotVal.Cmp(wantValues[i]) != 0 {
			t.Errorf("tx[%d] value = %s, want %s", i, gotVal.String(), wantValues[i].String())
		}
		wantData := common.FromHex(tx.Data)
		if !bytes.Equal(gotData, wantData) {
			t.Errorf("tx[%d] data = %x, want %x", i, gotData, wantData)
		}
	}
	if offset != len(packedBytes) {
		t.Errorf("unconsumed trailing bytes: offset=%d total=%d", offset, len(packedBytes))
	}
}

func TestParseValue(t *testing.T) {
	largeDec := "115792089237316195423570985008687907853269984665640564039457584007913129639935"
	cases := []struct {
		in   string
		want string
	}{
		{"", "0"},
		{"   ", "0"},
		{"0", "0"},
		{"0x0", "0"},
		{"0x00", "0"},
		{"42", "42"},
		{"  12345  ", "12345"},
		{"0xff", "255"},
		{"0X100", "256"},
		{largeDec, largeDec},
		{"not-a-number", "0"},
		{"0xzzzz", "0"},
	}
	for _, tc := range cases {
		got := parseValue(tc.in)
		if got.String() != tc.want {
			t.Errorf("parseValue(%q) = %s, want %s", tc.in, got.String(), tc.want)
		}
	}
}
