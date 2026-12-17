package erc20

import (
	"bytes"
	"context"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/ethclient"
	gethrpc "github.com/ethereum/go-ethereum/rpc"
)

type stubEthService struct {
	gotTo   string
	gotData string
	retHex  string
}

func (s *stubEthService) Call(args map[string]any, _ string) (hexutil.Bytes, error) {
	if to, ok := args["to"].(string); ok {
		s.gotTo = to
	}
	if data, ok := args["data"].(string); ok {
		s.gotData = data
	}
	if data, ok := args["input"].(string); ok && s.gotData == "" {
		s.gotData = data
	}
	return hexutil.Decode(s.retHex)
}

func TestBalanceOfABIPack(t *testing.T) {
	parsed, err := abi.JSON(strings.NewReader(balanceOfABI))
	if err != nil {
		t.Fatalf("parse balanceOfABI: %v", err)
	}

	wallet := common.HexToAddress("0x000000000000000000000000000000000000dEaD")
	calldata, err := parsed.Pack("balanceOf", wallet)
	if err != nil {
		t.Fatalf("pack balanceOf: %v", err)
	}

	// Standard ERC-20 balanceOf(address) selector is 0x70a08231.
	wantSelector, _ := hex.DecodeString("70a08231")
	if len(calldata) != 36 {
		t.Fatalf("calldata len = %d, want 36", len(calldata))
	}
	if !bytes.Equal(calldata[:4], wantSelector) {
		t.Errorf("selector = %x, want %x", calldata[:4], wantSelector)
	}
	gotAddr := common.BytesToAddress(calldata[4:])
	if gotAddr != wallet {
		t.Errorf("encoded wallet = %s, want %s", gotAddr.Hex(), wallet.Hex())
	}
}

func TestBalanceOfInProc(t *testing.T) {
	// 123.456789 USDC (6 decimals) = 123456789 = 0x75bcd15
	wantBal := big.NewInt(123_456_789)
	padded := common.LeftPadBytes(wantBal.Bytes(), 32)

	stub := &stubEthService{retHex: hexutil.Encode(padded)}
	srv := gethrpc.NewServer()
	defer srv.Stop()
	if err := srv.RegisterName("eth", stub); err != nil {
		t.Fatalf("register stub eth service: %v", err)
	}
	rpcClient := gethrpc.DialInProc(srv)
	defer rpcClient.Close()

	ethClient := ethclient.NewClient(rpcClient)
	defer ethClient.Close()

	wallet := common.HexToAddress("0x1111111111111111111111111111111111111111")
	got, err := BalanceOf(context.Background(), ethClient, USDCAddress, wallet)
	if err != nil {
		t.Fatalf("BalanceOf error: %v", err)
	}
	if got.Cmp(wantBal) != 0 {
		t.Errorf("BalanceOf = %s, want %s", got.String(), wantBal.String())
	}
	if !strings.EqualFold(stub.gotTo, USDCAddress.Hex()) {
		t.Errorf("eth_call to = %s, want %s", stub.gotTo, USDCAddress.Hex())
	}
	if !strings.HasPrefix(stub.gotData, "0x70a08231") {
		t.Errorf("eth_call data = %s, want 0x70a08231 prefix", stub.gotData)
	}
}
