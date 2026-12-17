package gnosis_safe

import (
	"bytes"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

const (
	// Standard Anvil/Hardhat account #0 test key (publicly known, never holds real funds).
	testPrivateKeyHex = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
	testSignerAddrHex = "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"

	// Independently computed via pure-Python Keccak-256 implementing Gnosis Safe v1.3.0
	// EIP-712 SafeTx hashing (DOMAIN_SEPARATOR_TYPEHASH = 0x47e79534..., SAFE_TX_TYPEHASH = 0xbb8310d4...)
	// and Polymarket py-builder-relayer-client's EIP-191 prefixing:
	//   eip712_digest  = keccak256(0x1901 || domainSeparator || safeTxStructHash)
	//   eip191_prefixed = keccak256("\x19Ethereum Signed Message:\n32" || eip712_digest)
	// for chainID=137, safe=0x...1234, to=0xDDeeAa...00aA, data=0xdeadbeef, value=0, op=0, nonce=0.
	expectedSafeTxDigestHex   = "0x6d38c5259c66a70935c0a964303b01db4c11fc31d4236ecf6059277c12ff45e2"
	expectedPrefixedDigestHex = "0x97a4dc867450a9b3810d1e529a02c1917378e74735a9ba4962baf2a5e053b5ba"
)

func newTestFixture(t *testing.T) (*PrivateKeySigner, common.Address, *SafeTransaction, []byte) {
	t.Helper()

	key, err := crypto.HexToECDSA(testPrivateKeyHex)
	if err != nil {
		t.Fatalf("parse test key: %v", err)
	}
	chainID := big.NewInt(137)
	signer := NewPrivateKeySigner(key, chainID)
	if signer.Address() != common.HexToAddress(testSignerAddrHex) {
		t.Fatalf("signer address = %s, want %s", signer.Address().Hex(), testSignerAddrHex)
	}

	safeAddr := common.HexToAddress("0x0000000000000000000000000000000000001234")
	tx := &SafeTransaction{
		Data: TransactionData{
			To:        common.HexToAddress("0xDDeeAa11220000000000000000000000000000aA"),
			Value:     big.NewInt(0),
			Data:      common.FromHex("0xdeadbeef"),
			Operation: Call,
		},
		SafeTxGas:      big.NewInt(0),
		BaseGas:        big.NewInt(0),
		GasPrice:       big.NewInt(0),
		GasToken:       common.Address{},
		RefundReceiver: common.Address{},
		Nonce:          big.NewInt(0),
	}

	typedData := buildTypedData(chainID, safeAddr, tx)
	digest, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		t.Fatalf("eip-712 digest: %v", err)
	}
	return signer, safeAddr, tx, digest
}

// unpackSafeEthSignForRecovery mirrors Safe's checkNSignatures (v > 30) branch:
// EVM ecrecover receives (v - 4) in {27, 28}, which go-ethereum's crypto.SigToPub
// expects as recovery ID (v - 4 - 27) = (v - 31) in {0, 1}.
func unpackSafeEthSignForRecovery(t *testing.T, packed []byte) []byte {
	t.Helper()
	if len(packed) != 65 {
		t.Fatalf("packed signature length = %d, want 65", len(packed))
	}
	if packed[64] != 31 && packed[64] != 32 {
		t.Fatalf("packed v = %d, want 31 or 32", packed[64])
	}
	raw := make([]byte, 65)
	copy(raw[:64], packed[:64])
	raw[64] = packed[64] - 31
	return raw
}

func TestPrivateKeySignerSignRecovery(t *testing.T) {
	signer, safeAddr, tx, digest := newTestFixture(t)

	packed, err := signer.Sign(safeAddr, tx)
	if err != nil {
		t.Fatalf("Sign error: %v", err)
	}
	if len(packed) != 65 {
		t.Fatalf("signature length = %d, want 65", len(packed))
	}
	if packed[64] != 31 && packed[64] != 32 {
		t.Fatalf("packed v = %d, want 31 or 32 (Safe EIP-191 convention)", packed[64])
	}

	rawSig := unpackSafeEthSignForRecovery(t, packed)

	// Positive assertion: Safe's checkNSignatures (v > 30) prefixes dataHash with
	// "\x19Ethereum Signed Message:\n32" (accounts.TextHash) before ecrecover.
	prefixed := accounts.TextHash(digest)
	pub, err := crypto.SigToPub(prefixed, rawSig)
	if err != nil {
		t.Fatalf("SigToPub(prefixed): %v", err)
	}
	recoveredPrefixed := crypto.PubkeyToAddress(*pub)
	if recoveredPrefixed != signer.Address() {
		t.Errorf("recovered from EIP-191 prefixed hash = %s, want %s", recoveredPrefixed.Hex(), signer.Address().Hex())
	}

	// Negative assertion: recovering against the raw EIP-712 digest must NOT
	// match the signer, pinning that Sign signs the EIP-191 prefixed digest.
	pubRaw, err := crypto.SigToPub(digest, rawSig)
	if err != nil {
		t.Fatalf("SigToPub(raw digest): %v", err)
	}
	recoveredRaw := crypto.PubkeyToAddress(*pubRaw)
	if recoveredRaw == signer.Address() {
		t.Errorf("recovered from raw unprefixed digest unexpectedly matched signer %s (signature lacks EIP-191 prefix)", signer.Address().Hex())
	}
}

func TestPrivateKeySignerCrossCheckPrefixedHash(t *testing.T) {
	signer, safeAddr, tx, digest := newTestFixture(t)

	wantDigest := common.FromHex(expectedSafeTxDigestHex)
	if !bytes.Equal(digest, wantDigest) {
		t.Fatalf("EIP-712 digest = %x, want independent reference %x", digest, wantDigest)
	}

	manualPrefixed := crypto.Keccak256(append([]byte("\x19Ethereum Signed Message:\n32"), digest...))
	textHashed := accounts.TextHash(digest)
	wantPrefixed := common.FromHex(expectedPrefixedDigestHex)

	if !bytes.Equal(textHashed, manualPrefixed) {
		t.Fatalf("accounts.TextHash(digest) = %x, want manual keccak %x", textHashed, manualPrefixed)
	}
	if !bytes.Equal(textHashed, wantPrefixed) {
		t.Fatalf("accounts.TextHash(digest) = %x, want independent reference %x", textHashed, wantPrefixed)
	}

	packed, err := signer.Sign(safeAddr, tx)
	if err != nil {
		t.Fatalf("Sign error: %v", err)
	}
	rawSig := unpackSafeEthSignForRecovery(t, packed)
	pub, err := crypto.SigToPub(wantPrefixed, rawSig)
	if err != nil {
		t.Fatalf("SigToPub(independent prefixed constant): %v", err)
	}
	if got := crypto.PubkeyToAddress(*pub); got != signer.Address() {
		t.Errorf("recovered from independent prefixed constant = %s, want %s", got.Hex(), signer.Address().Hex())
	}
}

func TestPrivateKeySignerSignDeterministic(t *testing.T) {
	signer, safeAddr, tx, _ := newTestFixture(t)

	sig1, err := signer.Sign(safeAddr, tx)
	if err != nil {
		t.Fatalf("first Sign error: %v", err)
	}
	sig2, err := signer.Sign(safeAddr, tx)
	if err != nil {
		t.Fatalf("second Sign error: %v", err)
	}
	if !bytes.Equal(sig1, sig2) {
		t.Fatalf("Sign is not deterministic: first=%x second=%x", sig1, sig2)
	}
}

func TestPackSafeSignature(t *testing.T) {
	rs := bytes.Repeat([]byte{0xab}, 64)

	validCases := []struct {
		name  string
		inV   byte
		wantV byte
	}{
		{name: "recovery_id_0_maps_to_31", inV: 0, wantV: 31},
		{name: "recovery_id_1_maps_to_32", inV: 1, wantV: 32},
		{name: "secp_v_27_maps_to_31", inV: 27, wantV: 31},
		{name: "secp_v_28_maps_to_32", inV: 28, wantV: 32},
	}

	results := make(map[byte][]byte, len(validCases))
	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			in := append(append([]byte(nil), rs...), tc.inV)
			got, err := PackSafeSignature(in)
			if err != nil {
				t.Fatalf("PackSafeSignature(v=%d) unexpected err: %v", tc.inV, err)
			}
			if len(got) != 65 {
				t.Fatalf("len = %d, want 65", len(got))
			}
			if !bytes.Equal(got[:64], rs) {
				t.Errorf("r||s altered: got %x, want %x", got[:64], rs)
			}
			if got[64] != tc.wantV {
				t.Errorf("v = %d, want %d", got[64], tc.wantV)
			}
			if in[64] != tc.inV {
				t.Errorf("input slice mutated: in[64] = %d, want %d", in[64], tc.inV)
			}
			results[tc.inV] = got
		})
	}

	if !bytes.Equal(results[0], results[27]) {
		t.Errorf("v=0 (%x) and v=27 (%x) must map identically to 31", results[0], results[27])
	}
	if !bytes.Equal(results[1], results[28]) {
		t.Errorf("v=1 (%x) and v=28 (%x) must map identically to 32", results[1], results[28])
	}

	invalidV := []byte{2, 26, 29, 30, 31, 32, 35, 255}
	for _, v := range invalidV {
		in := append(append([]byte(nil), rs...), v)
		if got, err := PackSafeSignature(in); err == nil {
			t.Errorf("PackSafeSignature(v=%d) = %x, want error", v, got)
		}
	}

	for _, length := range []int{0, 64, 66} {
		if got, err := PackSafeSignature(make([]byte, length)); err == nil {
			t.Errorf("PackSafeSignature(len=%d) = %x, want error", length, got)
		}
	}
}
