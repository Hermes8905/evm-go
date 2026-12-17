# evm-go

General-purpose EVM on-chain Go utilities extracted for shared use across Go services and SDKs.

- Module path: `github.com/Hermes8905/evm-go`
- Go version: `1.26.8`
- Dependencies: standard library + `github.com/ethereum/go-ethereum v1.17.3`
- No implicit environment variable reads: all RPC endpoints, keys, and search windows are passed explicitly.

## Packages

| Package | Purpose |
| --- | --- |
| `erc20` | Polygon USDC.e address constant (`USDCAddress`) and ERC-20 `BalanceOf` RPC call helper. |
| `multisend` | Canonical Safe MultiSend contract address (`MultiSendAddress` / `Address()`) and `Encode` transaction batch packer. |
| `gnosis_safe` | Deterministic CREATE2 Safe address derivation (`DeriveSafeAddress`), Polygon/Amoy chain configs, single/MultiSend Safe transaction builder (`Safe`), and EIP-712 + EIP-191 Safe signer (`PrivateKeySigner`, `PackSafeSignature`). |
| `rpc` | Thin `ethclient.Dial` wrapper with explicit RPC URL validation (`Dial`). |
| `uma` | UMA Optimistic Oracle v2 ABIs, `Client` (`GetRequest`, `ProposePrice`), `Proposer` (`ProposeMarketOutcome`), and pure encoding/decoding/outcome helpers. |

## Usage

### Dial RPC & Read ERC-20 Balance

```go
client, err := rpc.Dial(rpcURL)
if err != nil {
	return err
}
defer client.Close()

balance, err := erc20.BalanceOf(ctx, client, erc20.USDCAddress, walletAddr)
```

### Build & Sign a Gnosis Safe Transaction

```go
safeAddr, err := gnosis_safe.DeriveSafeAddress(ownerAddr, 137)
if err != nil {
	return err
}

safe, err := gnosis_safe.NewSafe(safeAddr, 137)
if err != nil {
	return err
}

safeTx, err := safe.CreateTransaction([]gnosis_safe.Transaction{
	{To: targetHex, Value: "0", Data: calldataHex},
}, nonce)
if err != nil {
	return err
}

signer := gnosis_safe.NewPrivateKeySigner(privateKey, big.NewInt(137))
sig, err := safe.SignTransaction(safeTx, signer)
```

### Initialize a UMA Client / Proposer (Explicit Config)

```go
client, err := uma.NewClient(uma.ClientConfig{
	RPCURL:     rpcURL,
	PrivateKey: privateKey, // or PrivateKeyHex: hexKey
})
if err != nil {
	return err
}
defer client.Close()

proposer, err := uma.NewProposer(uma.ProposerConfig{
	RPCURL:         rpcURL,
	PrivateKey:     privateKey,
	BlockRadius:    5000,  // optional; 0 defaults to DefaultProposalBlockRadius
	LookbackBlocks: 20000, // optional; 0 defaults to DefaultProposalLookbackBlocks
})
if err != nil {
	return err
}
defer proposer.Close()
```

## Running Tests

All unit tests run completely offline (no external RPC calls or real private keys):

```bash
go build ./...
go vet ./...
go test -race ./...
```
