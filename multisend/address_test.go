package multisend

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestAddress(t *testing.T) {
	const wantHex = "0xA238CBeb142c10Ef7Ad8442C6D1f9E89e07e7761"
	if MultiSendAddress != wantHex {
		t.Errorf("MultiSendAddress = %s, want %s", MultiSendAddress, wantHex)
	}
	addr := Address()
	if addr == (common.Address{}) {
		t.Fatal("Address() must not be zero")
	}
	if addr.Hex() != wantHex {
		t.Errorf("Address().Hex() = %s, want %s", addr.Hex(), wantHex)
	}
}
