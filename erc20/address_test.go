package erc20

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestUSDCAddress(t *testing.T) {
	const wantHex = "0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174"
	if USDCAddress == (common.Address{}) {
		t.Fatal("USDCAddress must not be zero")
	}
	if got := USDCAddress.Hex(); got != wantHex {
		t.Errorf("USDCAddress.Hex() = %s, want %s", got, wantHex)
	}
}
