package gnosis_safe

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestGetConfigForChain(t *testing.T) {
	wantFactory := common.HexToAddress("0xaacFeEa03eb1561C4e67d661e40682Bd20E3541b")
	wantInitHash := common.HexToHash("0x2bce2127ff07fb632d16c8347c4ebf501f4841168bed00d9e6ef715ddb6fcecf")

	for _, chainID := range []uint64{137, 80002} {
		cfg, err := GetConfigForChain(chainID)
		if err != nil {
			t.Fatalf("GetConfigForChain(%d) unexpected error: %v", chainID, err)
		}
		if cfg.ChainID != chainID {
			t.Errorf("ChainID = %d, want %d", cfg.ChainID, chainID)
		}
		if cfg.SafeFactoryAddr != wantFactory {
			t.Errorf("SafeFactoryAddr = %s, want %s", cfg.SafeFactoryAddr.Hex(), wantFactory.Hex())
		}
		if cfg.SafeInitCodeHash != wantInitHash {
			t.Errorf("SafeInitCodeHash = %s, want %s", cfg.SafeInitCodeHash.Hex(), wantInitHash.Hex())
		}
	}

	for _, unsupported := range []uint64{0, 1, 10, 42161} {
		if _, err := GetConfigForChain(unsupported); err == nil {
			t.Errorf("GetConfigForChain(%d) = nil error, want error", unsupported)
		}
	}
}
