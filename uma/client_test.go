package uma

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestNewClientValidation(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	t.Run("missing_rpc_url", func(t *testing.T) {
		_, err := NewClient(ClientConfig{
			RPCURL:     "   ",
			PrivateKey: key,
		})
		if err == nil || !strings.Contains(err.Error(), "rpc URL not configured") {
			t.Fatalf("err = %v, want rpc URL not configured", err)
		}
	})

	t.Run("missing_private_key", func(t *testing.T) {
		_, err := NewClient(ClientConfig{
			RPCURL: "http://127.0.0.1:8545",
		})
		if err == nil || !strings.Contains(err.Error(), "private key not configured") {
			t.Fatalf("err = %v, want private key not configured", err)
		}
	})

	t.Run("invalid_private_key_hex", func(t *testing.T) {
		_, err := NewClient(ClientConfig{
			RPCURL:        "http://127.0.0.1:8545",
			PrivateKeyHex: "0xnothex",
		})
		if err == nil || !strings.Contains(err.Error(), "parse private key") {
			t.Fatalf("err = %v, want parse private key error", err)
		}
	})

	t.Run("invalid_rpc_url_scheme", func(t *testing.T) {
		_, err := NewClient(ClientConfig{
			RPCURL:     "://bad-url",
			PrivateKey: key,
		})
		if err == nil || !strings.Contains(err.Error(), "connect RPC") {
			t.Fatalf("err = %v, want connect RPC error", err)
		}
	})
}

func TestResolvePrivateKey(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	wantAddr := crypto.PubkeyToAddress(key.PublicKey)
	rawHex := hex.EncodeToString(crypto.FromECDSA(key))

	t.Run("direct_ecdsa_key", func(t *testing.T) {
		got, err := resolvePrivateKey(ClientConfig{PrivateKey: key, PrivateKeyHex: "invalid"})
		if err != nil {
			t.Fatalf("resolvePrivateKey: %v", err)
		}
		if crypto.PubkeyToAddress(got.PublicKey) != wantAddr {
			t.Errorf("address mismatch")
		}
	})

	for _, tc := range []struct {
		name string
		hex  string
	}{
		{"bare_hex", rawHex},
		{"lower_0x_prefix", "0x" + rawHex},
		{"upper_0X_prefix", "0X" + rawHex},
		{"trimmed_whitespace", "  0x" + rawHex + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolvePrivateKey(ClientConfig{PrivateKeyHex: tc.hex})
			if err != nil {
				t.Fatalf("resolvePrivateKey(%s): %v", tc.name, err)
			}
			if crypto.PubkeyToAddress(got.PublicKey) != wantAddr {
				t.Errorf("address = %s, want %s", crypto.PubkeyToAddress(got.PublicKey).Hex(), wantAddr.Hex())
			}
		})
	}
}

func TestClientNilSafeHelpers(t *testing.T) {
	var c Client
	c.Close()
	if c.EthClient() != nil {
		t.Errorf("zero Client.EthClient() = %v, want nil", c.EthClient())
	}
}
