package gnosis_safe

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestDeriveSafeAddress(t *testing.T) {
	owner := common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266")

	got137, err := DeriveSafeAddress(owner, 137)
	if err != nil {
		t.Fatalf("DeriveSafeAddress(137) error: %v", err)
	}
	if got137 == (common.Address{}) || got137 == owner {
		t.Fatalf("unexpected derived Safe address: %s", got137.Hex())
	}

	// Cross-check against manual CREATE2: keccak256(0xff || factory || keccak256(abi.encode(owner)) || initCodeHash)[12:]
	cfg, err := GetConfigForChain(137)
	if err != nil {
		t.Fatalf("GetConfigForChain(137): %v", err)
	}
	paddedOwner := common.LeftPadBytes(owner.Bytes(), 32)
	salt := crypto.Keccak256(paddedOwner)
	preimage := make([]byte, 0, 1+20+32+32)
	preimage = append(preimage, 0xff)
	preimage = append(preimage, cfg.SafeFactoryAddr.Bytes()...)
	preimage = append(preimage, salt...)
	preimage = append(preimage, cfg.SafeInitCodeHash.Bytes()...)
	want := common.BytesToAddress(crypto.Keccak256(preimage)[12:])
	if got137 != want {
		t.Errorf("DeriveSafeAddress = %s, want manual CREATE2 %s", got137.Hex(), want.Hex())
	}

	// Amoy (80002) shares the same factory & initCodeHash.
	got80002, err := DeriveSafeAddress(owner, 80002)
	if err != nil {
		t.Fatalf("DeriveSafeAddress(80002) error: %v", err)
	}
	if got80002 != got137 {
		t.Errorf("chain 80002 derived %s != chain 137 derived %s", got80002.Hex(), got137.Hex())
	}

	// Distinct owners must derive distinct Safe addresses.
	otherOwner := common.HexToAddress("0x70997970C51812dc3A010C7d01b50e0d17dc79C8")
	gotOther, err := DeriveSafeAddress(otherOwner, 137)
	if err != nil {
		t.Fatalf("DeriveSafeAddress(other) error: %v", err)
	}
	if gotOther == got137 {
		t.Errorf("distinct owners produced identical Safe address %s", gotOther.Hex())
	}
}

func TestDeriveSafeAddressUnsupportedChain(t *testing.T) {
	owner := common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266")
	if _, err := DeriveSafeAddress(owner, 1); err == nil {
		t.Fatal("DeriveSafeAddress(chain 1) = nil error, want error")
	}
}
