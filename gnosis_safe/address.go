package gnosis_safe

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// DeriveSafeAddress computes the deterministic Safe proxy address for an EOA
// using CREATE2, matching safe-core-sdk's safeFactory.predictSafeAddress.
func DeriveSafeAddress(owner common.Address, chainID uint64) (common.Address, error) {
	cfg, err := GetConfigForChain(chainID)
	if err != nil {
		return common.Address{}, err
	}

	addressType, err := abi.NewType("address", "", nil)
	if err != nil {
		return common.Address{}, fmt.Errorf("create address type: %w", err)
	}
	args := abi.Arguments{{Type: addressType}}
	encoded, err := args.Pack(owner)
	if err != nil {
		return common.Address{}, fmt.Errorf("encode owner: %w", err)
	}

	salt := common.BytesToHash(crypto.Keccak256(encoded))
	return crypto.CreateAddress2(
		cfg.SafeFactoryAddr,
		salt,
		cfg.SafeInitCodeHash.Bytes(),
	), nil
}
