package gnosis_safe

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// Signer signs Safe transaction hashes.
// Analgous to safe-core-sdk's signer (ethers/viem wallet).
type Signer interface {
	Address() common.Address
	Sign(safeAddr common.Address, tx *SafeTransaction) ([]byte, error)
}

// PrivateKeySigner implements Signer with an ECDSA private key.
type PrivateKeySigner struct {
	privateKey *ecdsa.PrivateKey
	chainID    *big.Int
	address    common.Address
}

func NewPrivateKeySigner(privateKey *ecdsa.PrivateKey, chainID *big.Int) *PrivateKeySigner {
	return &PrivateKeySigner{
		privateKey: privateKey,
		chainID:    chainID,
		address:    crypto.PubkeyToAddress(privateKey.PublicKey),
	}
}

func (s *PrivateKeySigner) Address() common.Address { return s.address }

// Sign signs a Safe transaction for submission via the Polymarket Relayer.
// safeAddr is the Safe wallet address (verifyingContract in the EIP-712
// domain). It computes the 32-byte EIP-712 SafeTx digest, applies the EIP-191
// prefix ("\x19Ethereum Signed Message:\n32" || digest) via accounts.TextHash,
// signs the prefixed hash, and packs v into 31/32 to match Safe's
// checkNSignatures (v > 30) branch and Polymarket Relayer's protocol.
func (s *PrivateKeySigner) Sign(safeAddr common.Address, tx *SafeTransaction) ([]byte, error) {
	typedData := buildTypedData(s.chainID, safeAddr, tx)
	digest, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return nil, fmt.Errorf("eip-712 hash: %w", err)
	}

	prefixed := accounts.TextHash(digest)
	sig, err := crypto.Sign(prefixed, s.privateKey)
	if err != nil {
		return nil, fmt.Errorf("ecdsa sign: %w", err)
	}
	return PackSafeSignature(sig)
}

// buildTypedData constructs the EIP-712 TypedData for a Safe transaction,
// matching safe-core-sdk's internal hashing logic.
func buildTypedData(chainID *big.Int, safeAddr common.Address, tx *SafeTransaction) apitypes.TypedData {
	data := hexutil.Bytes(tx.Data.Data)

	return apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "chainId", Type: "uint256"},
				{Name: "verifyingContract", Type: "address"},
			},
			"SafeTx": []apitypes.Type{
				{Name: "to", Type: "address"},
				{Name: "value", Type: "uint256"},
				{Name: "data", Type: "bytes"},
				{Name: "operation", Type: "uint8"},
				{Name: "safeTxGas", Type: "uint256"},
				{Name: "baseGas", Type: "uint256"},
				{Name: "gasPrice", Type: "uint256"},
				{Name: "gasToken", Type: "address"},
				{Name: "refundReceiver", Type: "address"},
				{Name: "nonce", Type: "uint256"},
			},
		},
		PrimaryType: "SafeTx",
		Domain: apitypes.TypedDataDomain{
			ChainId:           (*math.HexOrDecimal256)(chainID),
			VerifyingContract: safeAddr.Hex(),
		},
		Message: apitypes.TypedDataMessage{
			"to":             tx.Data.To.Hex(),
			"value":          tx.Data.Value.String(),
			"data":           data,
			"operation":      fmt.Sprintf("%d", tx.Data.Operation),
			"safeTxGas":      fmt.Sprintf("%d", tx.SafeTxGas.Uint64()),
			"baseGas":        fmt.Sprintf("%d", tx.BaseGas.Uint64()),
			"gasPrice":       tx.GasPrice.String(),
			"gasToken":       tx.GasToken.Hex(),
			"refundReceiver": tx.RefundReceiver.Hex(),
			"nonce":          fmt.Sprintf("%d", tx.Nonce.Uint64()),
		},
	}
}

// PackSafeSignature formats a 65-byte ECDSA signature for Safe contract
// verification under the Polymarket Relayer protocol.
//
// Input v may be crypto.Sign's raw recovery ID (0/1) or secp256k1 style
// (27/28); both map to 31/32 because the relayer protocol requires Safe's
// EIP-191 prefixed signature semantics (Safe checkNSignatures treats v > 30 as
// ecrecover(keccak256("\x19Ethereum Signed Message:\n32" || dataHash), v-4, r, s)).
// Callers must only pass signatures created over the EIP-191 prefixed digest;
// PrivateKeySigner.Sign guarantees this via accounts.TextHash.
//
// Provenance: Polymarket/py-builder-relayer-client builder/safe.py
// split_signature() (0/1 -> +31, 27/28 -> +4) and
// Polymarket/builder-relayer-client issue #18 (which clarified that viem's
// signMessage({ raw }) / personal_sign avoids the deprecated eth_sign RPC
// method while still applying the EIP-191 prefix and v=31/32 format).
func PackSafeSignature(signature []byte) ([]byte, error) {
	if len(signature) != 65 {
		return nil, fmt.Errorf("invalid signature length %d", len(signature))
	}
	packed := make([]byte, 65)
	copy(packed[:64], signature[:64])
	v := signature[64]
	switch v {
	case 0, 1:
		v += 31
	case 27, 28:
		v += 4
	default:
		return nil, fmt.Errorf("invalid signature v %d", v)
	}
	packed[64] = v
	return packed, nil
}
