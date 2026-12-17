package uma

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestABIsParseAndContainExpectedSymbols(t *testing.T) {
	t.Run("RequestPriceEventABI", func(t *testing.T) {
		parsed, err := abi.JSON(strings.NewReader(RequestPriceEventABI))
		if err != nil {
			t.Fatalf("parse RequestPriceEventABI: %v", err)
		}
		ev, ok := parsed.Events["RequestPrice"]
		if !ok {
			t.Fatal("missing RequestPrice event")
		}
		wantTopic := crypto.Keccak256Hash([]byte("RequestPrice(address,bytes32,uint256,bytes,address,uint256,uint256)"))
		if ev.ID != wantTopic {
			t.Errorf("RequestPrice topic = %s, want %s", ev.ID.Hex(), wantTopic.Hex())
		}
		if len(ev.Inputs.NonIndexed()) != 6 {
			t.Errorf("non-indexed input count = %d, want 6", len(ev.Inputs.NonIndexed()))
		}
		for _, method := range []string{"defaultProposerWhitelist", "getProposerWhitelistWithEnforcementStatus"} {
			if _, ok := parsed.Methods[method]; !ok {
				t.Errorf("missing method %s", method)
			}
		}
	})

	t.Run("OptimisticOracleABI", func(t *testing.T) {
		parsed, err := abi.JSON(strings.NewReader(OptimisticOracleABI))
		if err != nil {
			t.Fatalf("parse OptimisticOracleABI: %v", err)
		}
		for _, method := range []string{"getRequest", "proposePrice"} {
			if _, ok := parsed.Methods[method]; !ok {
				t.Errorf("missing method %s", method)
			}
		}
	})

	t.Run("ERC20AllowanceABI", func(t *testing.T) {
		parsed, err := abi.JSON(strings.NewReader(ERC20AllowanceABI))
		if err != nil {
			t.Fatalf("parse ERC20AllowanceABI: %v", err)
		}
		if got := hex.EncodeToString(parsed.Methods["allowance"].ID); got != "dd62ed3e" {
			t.Errorf("allowance selector = %s, want dd62ed3e", got)
		}
		if got := hex.EncodeToString(parsed.Methods["approve"].ID); got != "095ea7b3" {
			t.Errorf("approve selector = %s, want 095ea7b3", got)
		}
	})

	t.Run("AdapterOracleABI", func(t *testing.T) {
		parsed, err := abi.JSON(strings.NewReader(AdapterOracleABI))
		if err != nil {
			t.Fatalf("parse AdapterOracleABI: %v", err)
		}
		if _, ok := parsed.Methods["optimisticOracle"]; !ok {
			t.Fatal("missing optimisticOracle method")
		}
	})
}
